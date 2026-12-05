package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/air"
	"github.com/nicoleyson/vestaboard-note/internal/calendar"
	"github.com/nicoleyson/vestaboard-note/internal/clock"
	"github.com/nicoleyson/vestaboard-note/internal/countdown"
	"github.com/nicoleyson/vestaboard-note/internal/dewpoint"
	"github.com/nicoleyson/vestaboard-note/internal/discogs"
	"github.com/nicoleyson/vestaboard-note/internal/flights"
	"github.com/nicoleyson/vestaboard-note/internal/holiday"
	"github.com/nicoleyson/vestaboard-note/internal/moonphase"
	"github.com/nicoleyson/vestaboard-note/internal/pattern"
	"github.com/nicoleyson/vestaboard-note/internal/pollen"
	"github.com/nicoleyson/vestaboard-note/internal/rain"
	"github.com/nicoleyson/vestaboard-note/internal/satellites"
	"github.com/nicoleyson/vestaboard-note/internal/season"
	"github.com/nicoleyson/vestaboard-note/internal/sunscene"
	"github.com/nicoleyson/vestaboard-note/internal/suntime"
	"github.com/nicoleyson/vestaboard-note/internal/tearoff"
	"github.com/nicoleyson/vestaboard-note/internal/uv"
	"github.com/nicoleyson/vestaboard-note/internal/weather"
	"github.com/nicoleyson/vestaboard-note/internal/weekprogress"
)

// request carries what a board command needs to render.
type request struct {
	cfg     config
	operand string // optional positional argument, e.g. a pattern name
	now     time.Time
}

// display is the result of a board command: three rows of text and whether
// the content is unremarkable enough to skip under -skip-trivial.
type display struct {
	lines   [3]string
	trivial bool
}

type runFunc func(ctx context.Context, r request) (display, error)

// boardCommand produces content for the board. Every subcommand that sends
// to the board is defined once in boardCommands and shared by the CLI, the
// daemon, and the status preview.
type boardCommand struct {
	name string
	desc string
	// operand names the optional positional argument, or "" if the command
	// takes none.
	operand string
	// requires returns a non-nil error naming the missing config, if any.
	requires func(config) error
	run      runFunc
}

var boardCommands = []boardCommand{
	{"weather", "Current conditions", "", needLocation, locatedAt(weather.Fetch)},
	{"clock", "Date and time", "", nil, static(clock.Format)},
	{"calendar", "Next calendar event", "", needCalendar, runCalendar},
	{"moonphase", "Lunar phase", "", nil, static(moonphase.Format)},
	{"air", "Air quality index", "", needLocation, locatedTrivial(air.Fetch)},
	{"flights", "Aircraft overhead", "", needLocation, locatedTrivial(flights.Fetch)},
	{"countdown", "Days until configured event", "", nil, runCountdown},
	{"discogs", "Record matched to weather and time", "", needDiscogs, runDiscogs},
	{"pattern", "Random art and color patterns", "name", nil, runPattern},
	{"suntime", "Next sunrise or sunset time", "", needLocation, locatedAt(suntime.Fetch)},
	{"sunscene", "Next sunrise or sunset color art", "", needLocation, locatedAt(sunscene.Fetch)},
	{"pollen", "Pollen levels by type", "", needLocation, locatedTrivial(pollen.Fetch)},
	{"uv", "UV index with color scale", "", needLocation, located(uv.Fetch)},
	{"rain", "Precipitation level and intensity", "", needLocation, locatedTrivial(rain.Fetch)},
	{"dewpoint", "Dew point and relative humidity", "", needLocation, locatedTrivial(dewpoint.Fetch)},
	{"season", "Current astronomical season with color", "", nil, runSeason},
	{"holiday", "Today's public holiday by location", "", needLocation, runHoliday},
	{"satellites", "Notable satellites currently overhead", "", needLocation, locatedTrivial(satellites.Fetch)},
	{"tearoff", "Tear-off calendar showing today's date", "", nil, static(tearoff.Format)},
	{"weekprogress", "Week progress bar with day name", "", nil, static(weekprogress.Format)},
}

func lookupCommand(name string) (boardCommand, bool) {
	i := slices.IndexFunc(boardCommands, func(c boardCommand) bool { return c.name == name })
	if i < 0 {
		return boardCommand{}, false
	}
	return boardCommands[i], true
}

// check reports whether cfg has what the command needs.
func (c boardCommand) check(cfg config) error {
	if c.requires == nil {
		return nil
	}
	return c.requires(cfg)
}

// Requirements.

func needLocation(cfg config) error {
	if !cfg.hasLocation() {
		return errors.New("lat and lon required")
	}
	return nil
}

func needCalendar(cfg config) error {
	if len(cfg.ICalURLs) == 0 {
		return errors.New("ical_urls required")
	}
	return nil
}

func needDiscogs(cfg config) error {
	if cfg.DiscogsToken == "" || cfg.DiscogsUsername == "" {
		return errors.New("discogs_token and discogs_username required")
	}
	return needLocation(cfg)
}

// Adapters from package APIs to runFunc.

func static(f func(time.Time) [3]string) runFunc {
	return func(_ context.Context, r request) (display, error) {
		return display{lines: f(r.now)}, nil
	}
}

func located(f func(ctx context.Context, lat, lon float64) ([3]string, error)) runFunc {
	return func(ctx context.Context, r request) (display, error) {
		lines, err := f(ctx, r.cfg.Lat, r.cfg.Lon)
		return display{lines: lines}, err
	}
}

// locatedAt is located for fetchers that depend on the current time.
func locatedAt(f func(ctx context.Context, now time.Time, lat, lon float64) ([3]string, error)) runFunc {
	return func(ctx context.Context, r request) (display, error) {
		lines, err := f(ctx, r.now, r.cfg.Lat, r.cfg.Lon)
		return display{lines: lines}, err
	}
}

func locatedTrivial(f func(ctx context.Context, lat, lon float64) ([3]string, bool, error)) runFunc {
	return func(ctx context.Context, r request) (display, error) {
		lines, trivial, err := f(ctx, r.cfg.Lat, r.cfg.Lon)
		return display{lines: lines, trivial: trivial}, err
	}
}

func runCalendar(ctx context.Context, r request) (display, error) {
	lines, err := calendar.Fetch(ctx, r.now, r.cfg.ICalURLs)
	return display{lines: lines}, err
}

func runCountdown(_ context.Context, r request) (display, error) {
	return display{lines: countdown.Format(r.cfg.Countdowns, r.now)}, nil
}

func runDiscogs(ctx context.Context, r request) (display, error) {
	lines, err := discogs.Fetch(ctx, r.now, r.cfg.DiscogsUsername, r.cfg.DiscogsToken, r.cfg.Lat, r.cfg.Lon)
	return display{lines: lines}, err
}

func runHoliday(ctx context.Context, r request) (display, error) {
	lines, trivial, err := holiday.Fetch(ctx, r.now, r.cfg.Lat, r.cfg.Lon, r.cfg.holidayOptions())
	return display{lines: lines, trivial: trivial}, err
}

// holidayToday looks up today's holiday name. It is a variable so tests can stub it.
var holidayToday = holiday.Today

// patternChoices lists the operands accepted by the pattern subcommand.
var patternChoices = append([]string{"current", "random"}, pattern.Names...)

// runSeason needs no location: without one it assumes the northern hemisphere.
func runSeason(_ context.Context, r request) (display, error) {
	return display{lines: season.Format(r.now, r.cfg.Lat)}, nil
}

func runPattern(ctx context.Context, r request) (display, error) {
	switch r.operand {
	case "", "random":
		return display{lines: pattern.Random()}, nil
	case "current":
		if err := needLocation(r.cfg); err != nil {
			return display{}, fmt.Errorf("pattern current: %w", err)
		}
		// Without a holiday lookup the pattern falls back to the season.
		name, _ := holidayToday(ctx, r.now, r.cfg.Lat, r.cfg.Lon, r.cfg.holidayOptions())
		return display{lines: pattern.Current(r.now, r.cfg.Lat, name)}, nil
	default:
		lines, err := pattern.Generate(r.operand)
		return display{lines: lines}, err
	}
}

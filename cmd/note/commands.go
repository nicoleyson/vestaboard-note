package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"slices"
	"sync"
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
	"github.com/nicoleyson/vestaboard-note/internal/vestaboard"
	"github.com/nicoleyson/vestaboard-note/internal/weather"
	"github.com/nicoleyson/vestaboard-note/internal/weekprogress"
)

// display is the result of a board command: three rows of text and whether
// the content is unremarkable enough to skip under --skip-trivial.
type display struct {
	lines   [3]string
	trivial bool
}

// boardCommand produces content for the board. Every subcommand that sends
// to the board is defined once here and shared by the CLI, the daemon, and
// the status preview.
type boardCommand struct {
	name string
	desc string
	// operand names the optional positional argument, or "" if the command
	// takes none.
	operand string
	// requires returns a non-nil error naming the missing config, if any.
	requires func(cfg config) error
	run      func(cfg config, operand string, now time.Time) (display, error)
}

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

func noRequirements(config) error { return nil }

// static adapts a pure formatter.
func static(f func(time.Time) [3]string) func(config, string, time.Time) (display, error) {
	return func(_ config, _ string, now time.Time) (display, error) {
		return display{lines: f(now)}, nil
	}
}

// located adapts a location fetcher with no trivial signal.
func located(f func(lat, lon float64) ([3]string, error)) func(config, string, time.Time) (display, error) {
	return func(cfg config, _ string, _ time.Time) (display, error) {
		lines, err := f(cfg.Lat, cfg.Lon)
		return display{lines: lines}, err
	}
}

// locatedTrivial adapts a location fetcher that reports trivial content.
func locatedTrivial(f func(lat, lon float64) ([3]string, bool, error)) func(config, string, time.Time) (display, error) {
	return func(cfg config, _ string, _ time.Time) (display, error) {
		lines, trivial, err := f(cfg.Lat, cfg.Lon)
		return display{lines: lines, trivial: trivial}, err
	}
}

var boardCommands = []boardCommand{
	{"weather", "Current conditions", "", needLocation, located(weather.Fetch)},
	{"clock", "Date and time", "", noRequirements, static(clock.Format)},
	{"calendar", "Next calendar event", "", needCalendar, func(cfg config, _ string, _ time.Time) (display, error) {
		lines, err := calendar.Fetch(cfg.ICalURLs)
		return display{lines: lines}, err
	}},
	{"moonphase", "Lunar phase", "", noRequirements, static(moonphase.Format)},
	{"air", "Air quality index", "", needLocation, locatedTrivial(air.Fetch)},
	{"flights", "Aircraft overhead", "", needLocation, locatedTrivial(flights.Fetch)},
	{"countdown", "Days until configured event", "", noRequirements, func(cfg config, _ string, now time.Time) (display, error) {
		return display{lines: countdown.Format(cfg.Countdowns, now)}, nil
	}},
	{"discogs", "Record matched to weather and time", "", needDiscogs, func(cfg config, _ string, _ time.Time) (display, error) {
		lines, err := discogs.Fetch(cfg.DiscogsUsername, cfg.DiscogsToken, cfg.Lat, cfg.Lon)
		return display{lines: lines}, err
	}},
	{"pattern", "Random art and color patterns", "name", noRequirements, runPattern},
	{"suntime", "Next sunrise or sunset time", "", needLocation, located(suntime.Fetch)},
	{"sunscene", "Next sunrise or sunset color art", "", needLocation, located(sunscene.Fetch)},
	{"pollen", "Pollen levels by type", "", needLocation, locatedTrivial(pollen.Fetch)},
	{"uv", "UV index with color scale", "", needLocation, located(uv.Fetch)},
	{"rain", "Precipitation level and intensity", "", needLocation, locatedTrivial(rain.Fetch)},
	{"dewpoint", "Dew point and relative humidity", "", needLocation, locatedTrivial(dewpoint.Fetch)},
	{"season", "Current astronomical season with color", "", noRequirements, static(season.Format)},
	{"holiday", "Today's public holiday by location", "", needLocation, func(cfg config, _ string, _ time.Time) (display, error) {
		lines, trivial, err := holiday.FetchWithOptions(cfg.Lat, cfg.Lon, cfg.holidayOptions())
		return display{lines: lines, trivial: trivial}, err
	}},
	{"satellites", "Notable satellites currently overhead", "", needLocation, locatedTrivial(satellites.Fetch)},
	{"tearoff", "Tear-off calendar showing today's date", "", noRequirements, static(tearoff.Format)},
	{"weekprogress", "Week progress bar with day name", "", noRequirements, static(weekprogress.Format)},
}

// patternChoices lists the arguments accepted by the pattern subcommand.
var patternChoices = append([]string{"current", "random"}, pattern.Names...)

func runPattern(cfg config, name string, _ time.Time) (display, error) {
	if name == "" {
		name = "random"
	}
	switch name {
	case "random":
		return display{lines: pattern.Random()}, nil
	case "current":
		if err := needLocation(cfg); err != nil {
			return display{}, fmt.Errorf("pattern current: %w", err)
		}
		lines, err := pattern.Current(cfg.Lat, cfg.Lon)
		return display{lines: lines}, err
	default:
		lines, err := pattern.Generate(name)
		return display{lines: lines}, err
	}
}

func lookupCommand(name string) (boardCommand, bool) {
	i := slices.IndexFunc(boardCommands, func(c boardCommand) bool { return c.name == name })
	if i < 0 {
		return boardCommand{}, false
	}
	return boardCommands[i], true
}

// runOptions are the parsed arguments to a board command.
type runOptions struct {
	// skipTrivial sends nothing when the content is unremarkable.
	skipTrivial bool
	// operand is the optional positional argument, e.g. a pattern name.
	operand string
}

// usageError is a command-line mistake that has already been reported to
// the user along with usage text.
type usageError struct{ err error }

func (e *usageError) Error() string { return e.err.Error() }
func (e *usageError) Unwrap() error { return e.err }

// parseArgs parses a board command's arguments. Flags and the operand may
// appear in any order. Usage and errors are written to out; -h returns
// flag.ErrHelp and other mistakes return a *usageError.
func parseArgs(cmd boardCommand, args []string, out io.Writer) (runOptions, error) {
	var opts runOptions
	fs := flag.NewFlagSet(cmd.name, flag.ContinueOnError)
	fs.SetOutput(out)
	fs.BoolVar(&opts.skipTrivial, "skip-trivial", false, "send nothing when the content is unremarkable")
	fs.Usage = func() {
		operand := ""
		if cmd.operand != "" {
			operand = " [" + cmd.operand + "]"
		}
		fmt.Fprintf(out, "usage: note %s [flags]%s\n\n%s\n\nflags:\n", cmd.name, operand, cmd.desc)
		fs.PrintDefaults()
	}

	var operands []string
	for {
		if err := fs.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return runOptions{}, err
			}
			return runOptions{}, &usageError{err}
		}
		if fs.NArg() == 0 {
			break
		}
		operands = append(operands, fs.Arg(0))
		args = fs.Args()[1:]
	}

	switch {
	case len(operands) == 0:
	case len(operands) == 1 && cmd.operand != "":
		opts.operand = operands[0]
	default:
		err := fmt.Errorf("%s: unexpected argument %q", cmd.name, operands[len(operands)-1])
		fmt.Fprintln(out, err)
		fs.Usage()
		return runOptions{}, &usageError{err}
	}
	return opts, nil
}

// errSkipped reports that a command intentionally sent nothing.
var errSkipped = errors.New("skipped")

// produce runs a board command and applies the shared post-processing:
// --skip-trivial, and replacing content with the holiday sign on holidays
// (reported via overridden). It returns an error wrapping errSkipped when
// nothing should be sent.
func produce(cmd boardCommand, cfg config, opts runOptions, now time.Time) (lines [3]string, overridden bool, err error) {
	if err := cmd.requires(cfg); err != nil {
		return [3]string{}, false, fmt.Errorf("%s: %w", cmd.name, err)
	}
	out, err := cmd.run(cfg, opts.operand, now)
	if err != nil {
		return [3]string{}, false, fmt.Errorf("%s: %w", cmd.name, err)
	}
	if out.trivial && opts.skipTrivial {
		return [3]string{}, false, fmt.Errorf("%s: %w (trivial)", cmd.name, errSkipped)
	}
	if cmd.name != "holiday" && cfg.hasLocation() {
		if hl, active, err := holidays.today(cfg, now); err == nil && active {
			return hl, true, nil
		}
	}
	return out.lines, false, nil
}

// send pushes lines to the board. It is a variable so tests can stub it.
var send = sendToBoard

func sendToBoard(cfg config, lines [3]string) error {
	if cfg.Token == "" {
		return errors.New("token is required in config.yaml")
	}
	return vestaboard.New(cfg.Token).SendLines(lines)
}

// holidayCache memoizes today's holiday lookup so each command in the daemon
// does not repeat two network round-trips.
type holidayCache struct {
	mu     sync.Mutex
	key    string
	lines  [3]string
	active bool
	fetch  func(lat, lon float64, opts holiday.Options) ([3]string, bool, error)
}

var holidays = &holidayCache{fetch: holiday.FetchWithOptions}

func (h *holidayCache) today(cfg config, now time.Time) ([3]string, bool, error) {
	key := fmt.Sprintf("%s|%v|%v|%v|%v", now.Format(time.DateOnly), cfg.Lat, cfg.Lon, cfg.HolidayObservances, cfg.HolidayExclude)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.key == key {
		return h.lines, h.active, nil
	}
	lines, trivial, err := h.fetch(cfg.Lat, cfg.Lon, cfg.holidayOptions())
	if err != nil {
		return [3]string{}, false, err
	}
	h.key, h.lines, h.active = key, lines, !trivial
	return lines, !trivial, nil
}

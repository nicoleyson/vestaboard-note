package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/holiday"
	"github.com/nicoleyson/vestaboard-note/internal/vestaboard"
)

// errSkipped reports that a command intentionally sent nothing.
var errSkipped = errors.New("skipped")

// produce runs a board command and applies the shared post-processing:
// -skip-trivial, and replacing content with the holiday sign on holidays
// (reported via overridden). It returns an error wrapping errSkipped when
// nothing should be sent.
func produce(ctx context.Context, cmd boardCommand, cfg config, opts runOptions, now time.Time) (lines [3]string, overridden bool, err error) {
	if err := cmd.check(cfg); err != nil {
		return [3]string{}, false, fmt.Errorf("%s: %w", cmd.name, err)
	}
	out, err := cmd.run(ctx, request{cfg: cfg, operand: opts.operand, now: now})
	if err != nil {
		return [3]string{}, false, fmt.Errorf("%s: %w", cmd.name, err)
	}
	if out.trivial && opts.skipTrivial {
		return [3]string{}, false, fmt.Errorf("%s: %w (trivial)", cmd.name, errSkipped)
	}
	if cmd.name != "holiday" && cfg.hasLocation() {
		if sign, active, err := holidays.today(ctx, cfg, now); err == nil && active {
			return sign, true, nil
		}
	}
	return out.lines, false, nil
}

// send pushes lines to the board. It is a variable so tests can stub it.
var send = func(ctx context.Context, cfg config, lines [3]string) error {
	if cfg.Token == "" {
		return errors.New("token is required in config.yaml")
	}
	return vestaboard.New(cfg.Token).SendLines(ctx, lines)
}

// holidayCache memoizes today's holiday lookup so each command in the daemon
// does not repeat two network round-trips.
type holidayCache struct {
	mu     sync.Mutex
	key    string
	lines  [3]string
	active bool
	fetch  func(ctx context.Context, now time.Time, lat, lon float64, opts holiday.Options) ([3]string, bool, error)
}

var holidays = &holidayCache{fetch: holiday.Fetch}

func (h *holidayCache) today(ctx context.Context, cfg config, now time.Time) ([3]string, bool, error) {
	key := fmt.Sprintf("%s|%v|%v|%v|%v", now.Format(time.DateOnly), cfg.Lat, cfg.Lon, cfg.HolidayObservances, cfg.HolidayExclude)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.key == key {
		return h.lines, h.active, nil
	}
	lines, trivial, err := h.fetch(ctx, now, cfg.Lat, cfg.Lon, cfg.holidayOptions())
	if err != nil {
		return [3]string{}, false, err
	}
	h.key, h.lines, h.active = key, lines, !trivial
	return lines, !trivial, nil
}

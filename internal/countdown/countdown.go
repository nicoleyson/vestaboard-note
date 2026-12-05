// Package countdown shows the days remaining until configured events.
package countdown

import (
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/layout"
)

// Event is a dated occasion to count down to.
type Event struct {
	Label string    `yaml:"label"`
	Date  time.Time `yaml:"date"`
}

// Format renders the days until the nearest upcoming event, or since the
// most recent one if all are past. Days are counted by calendar date, so an
// event is "TODAY" all day.
func Format(events []Event, now time.Time) [3]string {
	if len(events) == 0 {
		return layout.Centered("COUNTDOWN", "NO EVENTS", "SET IN CONFIG")
	}
	next, days := nearest(events, now)
	return layout.Centered("COUNTDOWN", next.Label, layout.RelativeDays(days))
}

// nearest returns the soonest event today or later, or else the most
// recent past event, with its day offset from now.
func nearest(events []Event, now time.Time) (Event, int) {
	best, bestDays := events[0], daysBetween(now, events[0].Date)
	for _, e := range events[1:] {
		d := daysBetween(now, e.Date)
		switch {
		case d >= 0 && (bestDays < 0 || d < bestDays):
			best, bestDays = e, d
		case d < 0 && bestDays < 0 && d > bestDays:
			best, bestDays = e, d
		}
	}
	return best, bestDays
}

// daysBetween counts calendar days from now's date to date's date, each in
// its own time zone, ignoring the time of day.
func daysBetween(now, date time.Time) int {
	from := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	to := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	return int(to.Sub(from).Hours() / 24)
}

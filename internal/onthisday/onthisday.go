// Package onthisday renders a historical event for today from Wikipedia.
package onthisday

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/httpjson"
	"github.com/nicoleyson/vestaboard-note/internal/layout"
)

// apiURL is the events feed; the month and day are appended as path
// segments. It is a variable so tests can fake it.
var apiURL = "https://en.wikipedia.org/api/rest_v1/feed/onthisday/events"

type wikiEvent struct {
	Year int    `json:"year"`
	Text string `json:"text"`
}

type apiResponse struct {
	Events []wikiEvent `json:"events"`
}

// Fetch returns a historical event that happened on the day of t.
func Fetch(ctx context.Context, t time.Time) ([3]string, error) {
	url := fmt.Sprintf("%s/%d/%d", apiURL, t.Month(), t.Day())
	var data apiResponse
	if err := httpjson.Get(ctx, url, &data); err != nil {
		return [3]string{}, fmt.Errorf("wikipedia api: %w", err)
	}
	if len(data.Events) == 0 {
		return [3]string{}, fmt.Errorf("no events found for %s %d", t.Month().String()[:3], t.Day())
	}

	e, text := pickEvent(data.Events)
	return layout.Centered("ON THIS DAY", fmt.Sprintf("IN %d", e.Year), text), nil
}

// pickEvent picks a random event whose text fits on one row, or else a
// random event with its text truncated, and returns the text to show.
func pickEvent(events []wikiEvent) (wikiEvent, string) {
	var fits []wikiEvent
	for _, e := range events {
		if len(layout.Wrap(layout.StripEmoji(e.Text), layout.Cols)) == 1 {
			fits = append(fits, e)
		}
	}
	if len(fits) > 0 {
		e := fits[rand.Intn(len(fits))]
		return e, layout.StripEmoji(e.Text)
	}
	e := events[rand.Intn(len(events))]
	return e, layout.Truncate(layout.StripEmoji(e.Text), layout.Cols)
}

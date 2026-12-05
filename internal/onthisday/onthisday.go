// Package onthisday renders a historical event for today from Wikipedia.
package onthisday

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/httpjson"
	"github.com/nicoleyson/vestaboard-note/internal/layout"
)

var apiURL = "https://en.wikipedia.org/api/rest_v1/feed/onthisday/events/%d/%d"

type wikiEvent struct {
	Year int    `json:"year"`
	Text string `json:"text"`
}

type apiResponse struct {
	Events []wikiEvent `json:"events"`
}

// Fetch returns a historical event that happened on the day of t.
func Fetch(ctx context.Context, t time.Time) ([3]string, error) {
	url := fmt.Sprintf(apiURL, t.Month(), t.Day())
	var data apiResponse
	if err := httpjson.Get(ctx, url, &data); err != nil {
		return [3]string{}, fmt.Errorf("wikipedia api: %w", err)
	}
	if len(data.Events) == 0 {
		return [3]string{}, fmt.Errorf("no events found for %s %d", t.Month().String()[:3], t.Day())
	}

	e := pickEvent(data.Events)
	wrapped := layout.Wrap(layout.StripEmoji(e.Text), layout.Cols)

	row3 := ""
	if len(wrapped) > 0 {
		row3 = layout.Center(strings.TrimSpace(wrapped[0]), layout.Cols)
	}

	return [3]string{
		layout.Center("ON THIS DAY", layout.Cols),
		layout.Center(fmt.Sprintf("IN %d", e.Year), layout.Cols),
		row3,
	}, nil
}

func pickEvent(events []wikiEvent) wikiEvent {
	var clean []int
	for i, e := range events {
		wrapped := layout.Wrap(layout.StripEmoji(e.Text), layout.Cols)
		if len(wrapped) > 0 && !endsWithTilde(wrapped[0]) {
			clean = append(clean, i)
		}
	}
	if len(clean) > 0 {
		return events[clean[rand.Intn(len(clean))]]
	}
	return events[rand.Intn(len(events))]
}

func endsWithTilde(s string) bool {
	runes := []rune(s)
	return len(runes) > 0 && runes[len(runes)-1] == '~'
}

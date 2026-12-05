// Package calendar shows the next upcoming event from iCal feeds.
package calendar

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	ics "github.com/arran4/golang-ical"
	"github.com/nicoleyson/vestaboard-note/internal/layout"
)

type event struct {
	uid     string
	start   time.Time
	summary string
}

func fetchURL(ctx context.Context, url string, client *http.Client) ([]event, error) {
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("calendar fetch %s returned HTTP %d", url, resp.StatusCode)
	}

	cal, err := ics.ParseCalendar(resp.Body)
	if err != nil {
		return nil, err
	}

	var events []event
	for _, e := range cal.Events() {
		start, err := e.GetStartAt()
		if err != nil {
			continue
		}
		summaryProp := e.GetProperty(ics.ComponentPropertySummary)
		uidProp := e.GetProperty(ics.ComponentPropertyUniqueId)
		if summaryProp == nil || uidProp == nil {
			continue
		}
		events = append(events, event{
			uid:     uidProp.Value,
			start:   start,
			summary: summaryProp.Value,
		})
	}
	return events, nil
}

// Fetch returns the next upcoming event across all iCal feeds in urls.
func Fetch(ctx context.Context, urls []string) ([3]string, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	seen := map[string]bool{}
	now := time.Now()
	// startOfDay is midnight local time today — all-day iCal events arrive as
	// midnight UTC, which is already "in the past" for any timezone west of UTC.
	// Including events that start on or after the beginning of the local day
	// ensures today's all-day events are never silently skipped.
	localNow := now.In(time.Local)
	startOfDay := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0, time.Local).UTC()
	cutoff := now.Add(7 * 24 * time.Hour)

	var fetchErrs []error
	var upcoming []event
	for _, url := range urls {
		events, err := fetchURL(ctx, url, client)
		if err != nil {
			fetchErrs = append(fetchErrs, err)
			continue
		}
		for _, e := range events {
			if seen[e.uid] {
				continue
			}
			seen[e.uid] = true
			if !e.start.Before(startOfDay) && e.start.Before(cutoff) {
				upcoming = append(upcoming, e)
			}
		}
	}

	if len(upcoming) == 0 {
		// Claiming "no events" while a feed is unreachable would hide the
		// failure, so report it instead.
		if len(fetchErrs) > 0 {
			return [3]string{}, fmt.Errorf("%d of %d calendar feeds failed: %w", len(fetchErrs), len(urls), errors.Join(fetchErrs...))
		}
		return [3]string{
			layout.Center("NO EVENTS", layout.Cols),
			layout.Center("NEXT 7 DAYS", layout.Cols),
			layout.Center("", layout.Cols),
		}, nil
	}

	slices.SortFunc(upcoming, func(a, b event) int { return a.start.Compare(b.start) })

	next := upcoming[0]
	localStart := next.start.Local()
	title := layout.Truncate(layout.StripEmoji(next.summary), layout.Cols)
	return [3]string{
		layout.Center(localStart.Format("Mon 1/2"), layout.Cols),
		layout.Center(localStart.Format("3:04PM"), layout.Cols),
		layout.Center(title, layout.Cols),
	}, nil
}

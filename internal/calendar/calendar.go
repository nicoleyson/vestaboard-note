// Package calendar shows the next upcoming event from iCal feeds.
package calendar

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	ics "github.com/arran4/golang-ical"

	"github.com/nicoleyson/vestaboard-note/internal/httpjson"
	"github.com/nicoleyson/vestaboard-note/internal/layout"
)

type event struct {
	uid     string
	start   time.Time
	summary string
}

// fetchFeed downloads and parses one iCal feed. Errors never include the
// URL: private iCal URLs embed a secret token and errors end up in logs.
func fetchFeed(ctx context.Context, feedURL string) ([]event, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, errors.New("invalid URL")
	}
	req.Header.Set("User-Agent", httpjson.UserAgent)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		var uerr *url.Error
		if errors.As(err, &uerr) {
			err = uerr.Err
		}
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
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
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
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
	for i, feedURL := range urls {
		events, err := fetchFeed(ctx, feedURL)
		if err != nil {
			fetchErrs = append(fetchErrs, fmt.Errorf("feed %d: %w", i+1, err))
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
		return layout.Centered("NO EVENTS", "NEXT 7 DAYS", ""), nil
	}

	slices.SortFunc(upcoming, func(a, b event) int { return a.start.Compare(b.start) })

	next := upcoming[0]
	localStart := next.start.Local()
	title := layout.Truncate(layout.StripEmoji(next.summary), layout.Cols)
	return layout.Centered(localStart.Format("Mon 1/2"), localStart.Format("3:04PM"), title), nil
}

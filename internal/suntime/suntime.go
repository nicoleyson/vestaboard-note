// Package suntime renders the time of the next sunrise or sunset.
package suntime

import (
	"context"
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/layout"
	"github.com/nicoleyson/vestaboard-note/internal/sunapi"
)

// Fetch renders the time of the next sunrise or sunset after now at lat/lon.
func Fetch(ctx context.Context, now time.Time, lat, lon float64) ([3]string, error) {
	rise, set, err := sunapi.FetchTimes(ctx, lat, lon, now)
	if err != nil {
		return [3]string{}, err
	}

	if now.After(set) {
		tomorrow := now.AddDate(0, 0, 1)
		rise, set, err = sunapi.FetchTimes(ctx, lat, lon, tomorrow)
		if err != nil {
			return [3]string{}, err
		}
	}

	label, color, at := "SUNSET", layout.Orange, set
	if now.Before(rise) {
		label, color, at = "SUNRISE", layout.Yellow, rise
	}
	at = at.In(now.Location())
	return layout.Card(color, label+" "+at.Format("3:04PM"), at.Format("Mon Jan 2")), nil
}

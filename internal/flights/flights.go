// Package flights reports aircraft currently overhead using OpenSky.
package flights

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/geo"
	"github.com/nicoleyson/vestaboard-note/internal/httpjson"
	"github.com/nicoleyson/vestaboard-note/internal/layout"
)

var apiURL = "https://opensky-network.org/api/states/all"

type apiResponse struct {
	States [][]any `json:"states"`
}

type aircraft struct {
	callsign string
	altitude float64
	origin   string
}

// Fetch returns the nearest aircraft overhead lat/lon. The bool is true
// when nothing is overhead or OpenSky is rate limiting.
func Fetch(ctx context.Context, lat, lon float64) ([3]string, bool, error) {
	const delta = 0.4 // degrees around the location to search
	url := fmt.Sprintf("%s?lamin=%f&lomin=%f&lamax=%f&lomax=%f",
		apiURL, lat-delta, lon-delta, lat+delta, lon+delta)

	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	var data apiResponse
	if err := httpjson.Get(ctx, url, &data); err != nil {
		var serr *httpjson.StatusError
		if errors.As(err, &serr) && serr.Code == http.StatusTooManyRequests {
			return layout.Centered("FLIGHTS", "RATE LIMITED", "TRY LATER"), true, nil
		}
		return [3]string{}, false, fmt.Errorf("opensky: %w", err)
	}

	ac := parseFirst(data.States)
	if ac == nil {
		return layout.Centered("FLIGHTS", "CLEAR SKIES", "NONE OVERHEAD"), true, nil
	}

	alt := ""
	if ac.altitude > 0 {
		if geo.IsFahrenheitCountry(lat, lon) {
			alt = fmt.Sprintf("%.0fFT", ac.altitude*3.28084)
		} else {
			alt = fmt.Sprintf("%.0fM", ac.altitude)
		}
		if ac.origin != "" {
			alt = ac.origin + " " + alt
		}
	}
	return layout.Centered("OVERHEAD", ac.callsign, alt), false, nil
}

func parseFirst(states [][]any) *aircraft {
	for _, s := range states {
		if len(s) < 8 {
			continue
		}
		callsign := ""
		if cs, ok := s[1].(string); ok {
			callsign = strings.TrimSpace(cs)
		}
		if callsign == "" {
			continue
		}
		altitude := 0.0
		if alt, ok := s[7].(float64); ok {
			altitude = alt
		}
		origin := ""
		if o, ok := s[2].(string); ok {
			origin = strings.ToUpper(strings.TrimSpace(o))
			if runes := []rune(origin); len(runes) > 4 {
				origin = string(runes[:4])
			}
		}
		return &aircraft{callsign: callsign, altitude: altitude, origin: origin}
	}
	return nil
}

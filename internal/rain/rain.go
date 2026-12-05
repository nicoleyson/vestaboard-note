// Package rain renders current precipitation level and intensity.
package rain

import (
	"context"
	"fmt"

	"github.com/nicoleyson/vestaboard-note/internal/httpjson"
	"github.com/nicoleyson/vestaboard-note/internal/layout"
)

var apiURL = "https://api.open-meteo.com/v1/forecast"

type apiResponse struct {
	Current struct {
		Precipitation float64 `json:"precipitation"`
	} `json:"current"`
}

// Fetch returns precipitation for lat/lon. The bool is true when it is
// not raining.
func Fetch(ctx context.Context, lat, lon float64) ([3]string, bool, error) {
	url := fmt.Sprintf(
		"%s?latitude=%f&longitude=%f&current=precipitation",
		apiURL, lat, lon,
	)
	var data apiResponse
	if err := httpjson.Get(ctx, url, &data); err != nil {
		return [3]string{}, false, fmt.Errorf("open-meteo rain: %w", err)
	}

	mm := data.Current.Precipitation
	intensity, color := classify(mm)

	var row2 string
	if mm > 0 {
		row2 = layout.Center(fmt.Sprintf("RAIN %.1fMM", mm), layout.Cols)
	} else {
		row2 = layout.Center("DRY", layout.Cols)
	}

	trivial := intensity == "NONE"
	return [3]string{
		layout.ColorRow(color),
		row2,
		layout.Center(intensity, layout.Cols),
	}, trivial, nil
}

// classify returns an intensity label and a Vestaboard color code based on
// precipitation in mm. open-meteo's precipitation_probability is hourly-only
// and silently returns 0 in the current-weather context, so we use mm only.
func classify(mm float64) (label string, color int) {
	switch {
	case mm >= 4.0:
		return "HEAVY", 67
	case mm >= 1.0:
		return "MODERATE", 67
	case mm > 0:
		return "LIGHT", 67
	default:
		return "NONE", 65
	}
}

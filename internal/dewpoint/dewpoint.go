// Package dewpoint renders dew point and relative humidity with a comfort label.
package dewpoint

import (
	"context"
	"fmt"

	"github.com/nicoleyson/vestaboard-note/internal/httpjson"
	"github.com/nicoleyson/vestaboard-note/internal/layout"
)

var apiURL = "https://api.open-meteo.com/v1/forecast"

type apiResponse struct {
	Current struct {
		DewPoint         float64 `json:"dew_point_2m"`
		RelativeHumidity int     `json:"relative_humidity_2m"`
	} `json:"current"`
}

// Fetch returns dew point and humidity for lat/lon. The bool is true when
// the air is dry.
func Fetch(ctx context.Context, lat, lon float64) ([3]string, bool, error) {
	url := fmt.Sprintf(
		"%s?latitude=%f&longitude=%f&current=dew_point_2m,relative_humidity_2m",
		apiURL, lat, lon,
	)
	var data apiResponse
	if err := httpjson.Get(ctx, url, &data); err != nil {
		return [3]string{}, false, fmt.Errorf("open-meteo dewpoint: %w", err)
	}

	dpC := data.Current.DewPoint
	dpF := dpC*9/5 + 32
	rh := data.Current.RelativeHumidity

	label, color := classify(dpF)
	trivial := label == "DRY"

	return layout.Card(color, fmt.Sprintf("DP %.0fF  RH %d%%", dpF, rh), label), trivial, nil
}

func classify(dpF float64) (label string, color int) {
	switch {
	case dpF <= 55:
		return "DRY", layout.Green
	case dpF <= 60:
		return "COMFY", layout.Yellow
	case dpF <= 65:
		return "HUMID", layout.Orange
	case dpF <= 70:
		return "MUGGY", layout.Red
	default:
		return "OPPRESSIVE", layout.Violet
	}
}

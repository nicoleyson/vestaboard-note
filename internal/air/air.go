// Package air renders the current air quality index from Open-Meteo.
package air

import (
	"context"
	"fmt"

	"github.com/nicoleyson/vestaboard-note/internal/httpjson"
	"github.com/nicoleyson/vestaboard-note/internal/layout"
)

var apiURL = "https://air-quality-api.open-meteo.com/v1/air-quality"

type apiResponse struct {
	Current struct {
		USAQI int `json:"us_aqi"`
	} `json:"current"`
}

// Fetch returns the air quality for lat/lon. The bool is true when air
// quality is good enough to be unremarkable.
func Fetch(ctx context.Context, lat, lon float64) ([3]string, bool, error) {
	url := fmt.Sprintf("%s?latitude=%f&longitude=%f&current=us_aqi", apiURL, lat, lon)
	var data apiResponse
	if err := httpjson.Get(ctx, url, &data); err != nil {
		return [3]string{}, false, fmt.Errorf("open-meteo air quality: %w", err)
	}

	aqi := data.Current.USAQI
	label, color := classify(aqi)

	trivial := label == "GOOD"
	return layout.Card(color, fmt.Sprintf("AQI %d", aqi), label), trivial, nil
}

func classify(aqi int) (label string, color int) {
	switch {
	case aqi <= 50:
		return "GOOD", layout.Green
	case aqi <= 100:
		return "MODERATE", layout.Yellow
	case aqi <= 150:
		return "UNHEALTHY+", layout.Orange
	case aqi <= 200:
		return "UNHEALTHY", layout.Red
	case aqi <= 300:
		return "VERY UNHLTHY", layout.Violet
	default:
		return "HAZARDOUS", layout.Black
	}
}

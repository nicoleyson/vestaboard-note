// Package air renders the current air quality index from Open-Meteo.
package air

import (
	"context"
	"fmt"

	"github.com/nicoleyson/vestaboard-note/internal/layout"
	"github.com/nicoleyson/vestaboard-note/internal/openmeteo"
)

type current struct {
	USAQI int `json:"us_aqi"`
}

// Fetch returns the air quality for lat/lon. The bool is true when air
// quality is good enough to be unremarkable.
func Fetch(ctx context.Context, lat, lon float64) ([3]string, bool, error) {
	c, err := openmeteo.Current[current](ctx, openmeteo.AirQualityURL, lat, lon)
	if err != nil {
		return [3]string{}, false, fmt.Errorf("open-meteo air quality: %w", err)
	}
	label, color := classify(c.USAQI)
	return layout.Card(color, fmt.Sprintf("AQI %d", c.USAQI), label), label == "GOOD", nil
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

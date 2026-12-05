// Package dewpoint renders dew point and relative humidity with a comfort label.
package dewpoint

import (
	"context"
	"fmt"

	"github.com/nicoleyson/vestaboard-note/internal/geo"
	"github.com/nicoleyson/vestaboard-note/internal/layout"
	"github.com/nicoleyson/vestaboard-note/internal/openmeteo"
)

type current struct {
	DewPoint         float64 `json:"dew_point_2m"`
	RelativeHumidity int     `json:"relative_humidity_2m"`
}

// Fetch returns dew point and humidity for lat/lon. The bool is true when
// the air is dry.
func Fetch(ctx context.Context, lat, lon float64) ([3]string, bool, error) {
	c, err := openmeteo.Current[current](ctx, openmeteo.ForecastURL, lat, lon)
	if err != nil {
		return [3]string{}, false, fmt.Errorf("open-meteo dewpoint: %w", err)
	}
	dpF := geo.Fahrenheit(c.DewPoint)
	label, color := classify(dpF)
	row2 := fmt.Sprintf("DP %.0fF  RH %d%%", dpF, c.RelativeHumidity)
	return layout.Card(color, row2, label), label == "DRY", nil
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

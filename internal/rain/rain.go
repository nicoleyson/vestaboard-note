// Package rain renders current precipitation level and intensity.
package rain

import (
	"context"
	"fmt"

	"github.com/nicoleyson/vestaboard-note/internal/layout"
	"github.com/nicoleyson/vestaboard-note/internal/openmeteo"
)

type current struct {
	Precipitation float64 `json:"precipitation"`
}

// Fetch returns precipitation for lat/lon. The bool is true when it is
// not raining.
func Fetch(ctx context.Context, lat, lon float64) ([3]string, bool, error) {
	c, err := openmeteo.Current[current](ctx, openmeteo.ForecastURL, lat, lon)
	if err != nil {
		return [3]string{}, false, fmt.Errorf("open-meteo rain: %w", err)
	}
	mm := c.Precipitation
	intensity, color := classify(mm)
	amount := "DRY"
	if mm > 0 {
		amount = fmt.Sprintf("RAIN %.1fMM", mm)
	}
	return layout.Card(color, amount, intensity), intensity == "NONE", nil
}

// classify returns an intensity label and a Vestaboard color code based on
// precipitation in mm. open-meteo's precipitation_probability is hourly-only
// and silently returns 0 in the current-weather context, so we use mm only.
func classify(mm float64) (label string, color int) {
	switch {
	case mm >= 4.0:
		return "HEAVY", layout.Blue
	case mm >= 1.0:
		return "MODERATE", layout.Blue
	case mm > 0:
		return "LIGHT", layout.Blue
	default:
		return "NONE", layout.Yellow
	}
}

// Package uv renders the UV index with a color scale.
package uv

import (
	"context"
	"fmt"

	"github.com/nicoleyson/vestaboard-note/internal/layout"
	"github.com/nicoleyson/vestaboard-note/internal/openmeteo"
)

type current struct {
	UVIndex float64 `json:"uv_index"`
}

// Fetch returns the current UV index for lat/lon.
func Fetch(ctx context.Context, lat, lon float64) ([3]string, error) {
	c, err := openmeteo.Current[current](ctx, openmeteo.ForecastURL, lat, lon)
	if err != nil {
		return [3]string{}, fmt.Errorf("open-meteo uv: %w", err)
	}
	label, color := classify(c.UVIndex)
	return layout.Card(color, fmt.Sprintf("UV INDEX %.0f", c.UVIndex), label), nil
}

func classify(idx float64) (label string, color int) {
	switch {
	case idx < 3:
		return "LOW", layout.Green
	case idx < 6:
		return "MODERATE", layout.Yellow
	case idx < 8:
		return "HIGH", layout.Orange
	case idx < 11:
		return "VERY HIGH", layout.Red
	default:
		return "EXTREME", layout.Violet
	}
}

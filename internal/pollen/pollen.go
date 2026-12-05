// Package pollen renders pollen levels by type from Open-Meteo.
package pollen

import (
	"context"
	"fmt"

	"github.com/nicoleyson/vestaboard-note/internal/layout"
	"github.com/nicoleyson/vestaboard-note/internal/openmeteo"
)

type current struct {
	Grass float64 `json:"grass_pollen"`
	Tree  float64 `json:"tree_pollen"`
	Weed  float64 `json:"weed_pollen"`
}

// Fetch returns pollen levels for lat/lon. The bool is true when all
// levels are low.
func Fetch(ctx context.Context, lat, lon float64) ([3]string, bool, error) {
	c, err := openmeteo.Current[current](ctx, openmeteo.AirQualityURL, lat, lon)
	if err != nil {
		return [3]string{}, false, fmt.Errorf("open-meteo pollen: %w", err)
	}
	dominant, level := dominantType(c.Grass, c.Tree, c.Weed)
	label, color := classify(level)
	return layout.Card(color, "POLLEN "+label, dominant), label == "LOW", nil
}

func dominantType(grass, tree, weed float64) (name string, val float64) {
	if grass >= tree && grass >= weed {
		return "GRASS", grass
	}
	if tree >= weed {
		return "TREE", tree
	}
	return "WEED", weed
}

func classify(val float64) (label string, color int) {
	switch {
	case val < 10:
		return "LOW", layout.Green
	case val < 50:
		return "MODERATE", layout.Yellow
	case val < 200:
		return "HIGH", layout.Orange
	default:
		return "V.HIGH", layout.Red
	}
}

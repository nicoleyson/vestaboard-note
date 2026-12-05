// Package pollen renders pollen levels by type from Open-Meteo.
package pollen

import (
	"context"
	"fmt"

	"github.com/nicoleyson/vestaboard-note/internal/httpjson"
	"github.com/nicoleyson/vestaboard-note/internal/layout"
)

var apiURL = "https://air-quality-api.open-meteo.com/v1/air-quality"

type apiResponse struct {
	Current struct {
		GrassPollen float64 `json:"grass_pollen"`
		TreePollen  float64 `json:"tree_pollen"`
		WeedPollen  float64 `json:"weed_pollen"`
	} `json:"current"`
}

// Fetch returns pollen levels for lat/lon. The bool is true when all
// levels are low.
func Fetch(ctx context.Context, lat, lon float64) ([3]string, bool, error) {
	url := fmt.Sprintf("%s?latitude=%f&longitude=%f&current=grass_pollen,tree_pollen,weed_pollen", apiURL, lat, lon)
	var data apiResponse
	if err := httpjson.Get(ctx, url, &data); err != nil {
		return [3]string{}, false, fmt.Errorf("open-meteo pollen: %w", err)
	}

	grass := data.Current.GrassPollen
	tree := data.Current.TreePollen
	weed := data.Current.WeedPollen

	dominant, dominantVal := dominantType(grass, tree, weed)
	label, color := classify(dominantVal)

	trivial := label == "LOW"
	return layout.Card(color, fmt.Sprintf("POLLEN %s", label), dominant), trivial, nil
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

// Package uv renders the UV index with a color scale.
package uv

import (
	"context"
	"fmt"

	"github.com/nicoleyson/vestaboard-note/internal/httpjson"
	"github.com/nicoleyson/vestaboard-note/internal/layout"
)

var apiURL = "https://api.open-meteo.com/v1/forecast"

type apiResponse struct {
	Current struct {
		UVIndex float64 `json:"uv_index"`
	} `json:"current"`
}

// Fetch returns the current UV index for lat/lon.
func Fetch(ctx context.Context, lat, lon float64) ([3]string, error) {
	url := fmt.Sprintf("%s?latitude=%f&longitude=%f&current=uv_index", apiURL, lat, lon)
	var data apiResponse
	if err := httpjson.Get(ctx, url, &data); err != nil {
		return [3]string{}, fmt.Errorf("open-meteo uv: %w", err)
	}

	idx := data.Current.UVIndex
	label, color := classify(idx)

	return layout.Card(color, fmt.Sprintf("UV INDEX %.0f", idx), label), nil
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

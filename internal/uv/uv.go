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

	return [3]string{
		layout.ColorRow(color),
		layout.Center(fmt.Sprintf("UV INDEX %.0f", idx), layout.Cols),
		layout.Center(label, layout.Cols),
	}, nil
}

func classify(idx float64) (label string, color int) {
	switch {
	case idx < 3:
		return "LOW", 66
	case idx < 6:
		return "MODERATE", 65
	case idx < 8:
		return "HIGH", 64
	case idx < 11:
		return "VERY HIGH", 63
	default:
		return "EXTREME", 68
	}
}

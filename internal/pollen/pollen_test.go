package pollen

import (
	"net/http"
	"strings"
	"testing"

	"github.com/nicoleyson/vestaboard-note/internal/apitest"
	"github.com/nicoleyson/vestaboard-note/internal/layout"
	"github.com/nicoleyson/vestaboard-note/internal/openmeteo"
)

func TestClassify(t *testing.T) {
	tests := []struct {
		val       float64
		wantLabel string
		wantColor int
	}{
		{0, "LOW", 66},
		{9.9, "LOW", 66},
		{10, "MODERATE", 65},
		{49.9, "MODERATE", 65},
		{50, "HIGH", 64},
		{199.9, "HIGH", 64},
		{200, "V.HIGH", 63},
		{500, "V.HIGH", 63},
	}
	for _, tt := range tests {
		label, color := classify(tt.val)
		if label != tt.wantLabel || color != tt.wantColor {
			t.Errorf("classify(%.1f) = (%q, %d), want (%q, %d)",
				tt.val, label, color, tt.wantLabel, tt.wantColor)
		}
	}
}

func TestDominantType(t *testing.T) {
	tests := []struct {
		grass, tree, weed float64
		wantName          string
	}{
		{10, 5, 3, "GRASS"},
		{5, 10, 3, "TREE"},
		{3, 5, 10, "WEED"},
		{10, 10, 5, "GRASS"},
		{5, 10, 10, "TREE"},
		{0, 0, 0, "GRASS"},
	}
	for _, tt := range tests {
		name, _ := dominantType(tt.grass, tt.tree, tt.weed)
		if name != tt.wantName {
			t.Errorf("dominantType(%.0f, %.0f, %.0f) = %q, want %q",
				tt.grass, tt.tree, tt.weed, name, tt.wantName)
		}
	}
}
func TestFetch(t *testing.T) {
	tests := []struct {
		current map[string]any
		want    [3]string
		trivial bool
	}{
		{map[string]any{"grass_pollen": 5, "tree_pollen": 60, "weed_pollen": 1}, layout.Card(layout.Orange, "POLLEN HIGH", "TREE"), false},
		{map[string]any{"grass_pollen": 1, "tree_pollen": 2, "weed_pollen": 3}, layout.Card(layout.Green, "POLLEN LOW", "WEED"), true},
	}
	for _, tt := range tests {
		apitest.Serve(t, &openmeteo.AirQualityURL, apitest.JSON(map[string]any{"current": tt.current}))
		lines, trivial, err := Fetch(t.Context(), 37.7, -122.4)
		if err != nil {
			t.Fatal(err)
		}
		if lines != tt.want || trivial != tt.trivial {
			t.Errorf("%v: Fetch = %q, %v; want %q, %v", tt.current, lines, trivial, tt.want, tt.trivial)
		}
	}
}

func TestFetchError(t *testing.T) {
	apitest.Serve(t, &openmeteo.AirQualityURL, apitest.Status(http.StatusServiceUnavailable))
	if _, _, err := Fetch(t.Context(), 37.7, -122.4); err == nil || !strings.Contains(err.Error(), "open-meteo pollen") {
		t.Errorf("Fetch error = %v, want a open-meteo pollen error", err)
	}
}

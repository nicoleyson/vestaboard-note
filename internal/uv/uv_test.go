package uv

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
		idx       float64
		wantLabel string
		wantColor int
	}{
		{0, "LOW", 66},
		{2.9, "LOW", 66},
		{3, "MODERATE", 65},
		{5.9, "MODERATE", 65},
		{6, "HIGH", 64},
		{7.9, "HIGH", 64},
		{8, "VERY HIGH", 63},
		{10.9, "VERY HIGH", 63},
		{11, "EXTREME", 68},
		{15, "EXTREME", 68},
	}
	for _, tt := range tests {
		label, color := classify(tt.idx)
		if label != tt.wantLabel || color != tt.wantColor {
			t.Errorf("classify(%.1f) = (%q, %d), want (%q, %d)",
				tt.idx, label, color, tt.wantLabel, tt.wantColor)
		}
	}
}
func TestFetch(t *testing.T) {
	tests := []struct {
		uv   float64
		want [3]string
	}{
		{9, layout.Card(layout.Red, "UV INDEX 9", "VERY HIGH")},
		{1.2, layout.Card(layout.Green, "UV INDEX 1", "LOW")},
	}
	for _, tt := range tests {
		apitest.Serve(t, &openmeteo.ForecastURL, apitest.JSON(map[string]any{"current": map[string]any{"uv_index": tt.uv}}))
		lines, err := Fetch(t.Context(), 37.7, -122.4)
		if err != nil {
			t.Fatal(err)
		}
		if lines != tt.want {
			t.Errorf("UV %v: Fetch = %q, want %q", tt.uv, lines, tt.want)
		}
	}
}

func TestFetchError(t *testing.T) {
	apitest.Serve(t, &openmeteo.ForecastURL, apitest.Status(http.StatusServiceUnavailable))
	if _, err := Fetch(t.Context(), 37.7, -122.4); err == nil || !strings.Contains(err.Error(), "open-meteo uv") {
		t.Errorf("Fetch error = %v, want an open-meteo uv error", err)
	}
}

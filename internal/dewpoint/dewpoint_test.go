package dewpoint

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
		dpF       float64
		wantLabel string
		wantColor int
	}{
		{0, "DRY", 66},
		{55, "DRY", 66},
		{55.1, "COMFY", 65},
		{60, "COMFY", 65},
		{60.1, "HUMID", 64},
		{65, "HUMID", 64},
		{65.1, "MUGGY", 63},
		{70, "MUGGY", 63},
		{70.1, "OPPRESSIVE", 68},
		{85, "OPPRESSIVE", 68},
	}
	for _, tt := range tests {
		label, color := classify(tt.dpF)
		if label != tt.wantLabel || color != tt.wantColor {
			t.Errorf("classify(%.1f) = (%q, %d), want (%q, %d)",
				tt.dpF, label, color, tt.wantLabel, tt.wantColor)
		}
	}
}
func TestFetch(t *testing.T) {
	tests := []struct {
		current map[string]any
		want    [3]string
		trivial bool
	}{
		{map[string]any{"dew_point_2m": 18.0, "relative_humidity_2m": 72}, layout.Card(layout.Orange, "DP 64F  RH 72%", "HUMID"), false},
		{map[string]any{"dew_point_2m": 5.0, "relative_humidity_2m": 30}, layout.Card(layout.Green, "DP 41F  RH 30%", "DRY"), true},
	}
	for _, tt := range tests {
		apitest.Serve(t, &openmeteo.ForecastURL, apitest.JSON(map[string]any{"current": tt.current}))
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
	apitest.Serve(t, &openmeteo.ForecastURL, apitest.Status(http.StatusServiceUnavailable))
	if _, _, err := Fetch(t.Context(), 37.7, -122.4); err == nil || !strings.Contains(err.Error(), "open-meteo dewpoint") {
		t.Errorf("Fetch error = %v, want a open-meteo dewpoint error", err)
	}
}

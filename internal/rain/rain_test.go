package rain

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
		mm        float64
		wantLabel string
		wantColor int
	}{
		{0, "NONE", 65},
		{0.01, "LIGHT", 67},
		{0.5, "LIGHT", 67},
		{1.0, "MODERATE", 67},
		{3.9, "MODERATE", 67},
		{4.0, "HEAVY", 67},
		{10.0, "HEAVY", 67},
	}
	for _, tt := range tests {
		label, color := classify(tt.mm)
		if label != tt.wantLabel || color != tt.wantColor {
			t.Errorf("classify(mm=%.2f) = (%q, %d), want (%q, %d)",
				tt.mm, label, color, tt.wantLabel, tt.wantColor)
		}
	}
}
func TestFetch(t *testing.T) {
	tests := []struct {
		current map[string]any
		want    [3]string
		trivial bool
	}{
		{map[string]any{"precipitation": 2.5}, layout.Card(layout.Blue, "RAIN 2.5MM", "MODERATE"), false},
		{map[string]any{"precipitation": 0}, layout.Card(layout.Yellow, "DRY", "NONE"), true},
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
	if _, _, err := Fetch(t.Context(), 37.7, -122.4); err == nil || !strings.Contains(err.Error(), "open-meteo rain") {
		t.Errorf("Fetch error = %v, want a open-meteo rain error", err)
	}
}

package air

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
		aqi       int
		wantLabel string
		wantColor int
	}{
		{0, "GOOD", 66},
		{50, "GOOD", 66},
		{51, "MODERATE", 65},
		{100, "MODERATE", 65},
		{101, "UNHEALTHY+", 64},
		{150, "UNHEALTHY+", 64},
		{151, "UNHEALTHY", 63},
		{200, "UNHEALTHY", 63},
		{201, "VERY UNHLTHY", 68},
		{300, "VERY UNHLTHY", 68},
		{301, "HAZARDOUS", 70},
		{500, "HAZARDOUS", 70},
	}
	for _, tt := range tests {
		label, color := classify(tt.aqi)
		if label != tt.wantLabel || color != tt.wantColor {
			t.Errorf("classify(%d) = (%q, %d), want (%q, %d)",
				tt.aqi, label, color, tt.wantLabel, tt.wantColor)
		}
	}
}
func TestFetch(t *testing.T) {
	tests := []struct {
		current map[string]any
		want    [3]string
		trivial bool
	}{
		{map[string]any{"us_aqi": 42}, layout.Card(layout.Green, "AQI 42", "GOOD"), true},
		{map[string]any{"us_aqi": 160}, layout.Card(layout.Red, "AQI 160", "UNHEALTHY"), false},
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
	if _, _, err := Fetch(t.Context(), 37.7, -122.4); err == nil || !strings.Contains(err.Error(), "open-meteo air quality") {
		t.Errorf("Fetch error = %v, want a open-meteo air quality error", err)
	}
}

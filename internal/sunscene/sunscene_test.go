package sunscene

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/apitest"
	"github.com/nicoleyson/vestaboard-note/internal/boardtest"
	"github.com/nicoleyson/vestaboard-note/internal/layout"

	"github.com/nicoleyson/vestaboard-note/internal/sunapi"
)

func TestSunRow(t *testing.T) {
	cases := []struct {
		progress float64
		wantRow  int
	}{
		{0.0, 2},  // deep dawn → bottom
		{0.10, 2}, // early morning → bottom
		{0.20, 1}, // morning → mid
		{0.50, 0}, // solar noon → top
		{0.80, 1}, // afternoon → mid
		{0.90, 2}, // dusk → bottom
		{1.0, 2},  // deep dusk → bottom
	}
	for _, tc := range cases {
		got := sunRow(tc.progress)
		if got != tc.wantRow {
			t.Errorf("sunRow(%v) = %d, want %d", tc.progress, got, tc.wantRow)
		}
	}
}

func TestRowColor_midday(t *testing.T) {
	// At solar noon (p=0.5), row 0 and 1 should be blue, row 2 orange
	if c := rowColor(0, 0, 0.5); c != layout.Blue {
		t.Errorf("rowColor(r=0, sr=0, p=0.5) = %d, want layout.Blue(%d)", c, layout.Blue)
	}
	if c := rowColor(1, 0, 0.5); c != layout.Blue {
		t.Errorf("rowColor(r=1, sr=0, p=0.5) = %d, want layout.Blue(%d)", c, layout.Blue)
	}
	if c := rowColor(2, 0, 0.5); c != layout.Orange {
		t.Errorf("rowColor(r=2, sr=0, p=0.5) = %d, want layout.Orange(%d)", c, layout.Orange)
	}
}

func TestRowColor_goldenHour(t *testing.T) {
	// At golden hour (p=0.87), row 0 should be violet, row 2 should be red
	if c := rowColor(0, 2, 0.87); c != layout.Violet {
		t.Errorf("rowColor(r=0, sr=2, p=0.87) = %d, want layout.Violet(%d)", c, layout.Violet)
	}
	if c := rowColor(2, 2, 0.87); c != layout.Red {
		t.Errorf("rowColor(r=2, sr=2, p=0.87) = %d, want layout.Red(%d)", c, layout.Red)
	}
}

func TestRowColor_deepDusk_sunRow(t *testing.T) {
	// At deep dusk (p=0.98), sun row → red, other rows → black
	sr := sunRow(0.98) // = 2
	if c := rowColor(sr, sr, 0.98); c != layout.Red {
		t.Errorf("rowColor(sunRow, sunRow, 0.98) = %d, want layout.Red(%d)", c, layout.Red)
	}
	if c := rowColor(0, sr, 0.98); c != layout.Black {
		t.Errorf("rowColor(0, sunRow, 0.98) = %d, want layout.Black(%d)", c, layout.Black)
	}
}

func TestNightRowColor(t *testing.T) {
	// Moon row always violet
	if c := nightRowColor(1, 1, 0.5); c != layout.Violet {
		t.Errorf("moon row: got %d, want layout.Violet(%d)", c, layout.Violet)
	}
	// Row below moon always violet
	if c := nightRowColor(2, 1, 0.5); c != layout.Violet {
		t.Errorf("row below moon: got %d, want layout.Violet(%d)", c, layout.Violet)
	}
	// Row above moon at deep night → black
	if c := nightRowColor(0, 1, 0.5); c != layout.Black {
		t.Errorf("row above moon at deep night: got %d, want layout.Black(%d)", c, layout.Black)
	}
	// Row above moon near dusk → violet
	if c := nightRowColor(0, 1, 0.10); c != layout.Violet {
		t.Errorf("row above moon near dusk (p=0.10): got %d, want layout.Violet(%d)", c, layout.Violet)
	}
}

func TestRenderDay_tileCounts(t *testing.T) {
	for _, p := range []float64{0.0, 0.1, 0.25, 0.5, 0.75, 0.9, 1.0} {
		lines := renderDay(p)
		boardtest.Check(t, lines)
	}
}

func TestRenderNight_tileCounts(t *testing.T) {
	for _, p := range []float64{0.0, 0.1, 0.5, 0.9, 1.0} {
		lines := renderNight(p)
		boardtest.Check(t, lines)
	}
}

func TestRenderDay_sunDiscPresent(t *testing.T) {
	// At solar noon the sun disc (yellow center tile) should appear in row 0
	lines := renderDay(0.5)
	sunRowIdx := sunRow(0.5)                         // = 0
	if !strings.Contains(lines[sunRowIdx], "{65}") { // yellow
		t.Errorf("renderDay(0.5): expected layout.Yellow tile in sun row %d, got %q", sunRowIdx, lines[sunRowIdx])
	}
}

func TestRenderNight_moonDiscPresent(t *testing.T) {
	// At mid-night the moon disc (white) should appear in the moon row
	lines := renderNight(0.5)
	moonRowIdx := sunRow(0.5)                         // same logic, = 0
	if !strings.Contains(lines[moonRowIdx], "{69}") { // white
		t.Errorf("renderNight(0.5): expected layout.White tile in moon row %d, got %q", moonRowIdx, lines[moonRowIdx])
	}
}

func makeSunServer(t *testing.T, rise, set string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "OK",
			"results": map[string]string{
				"sunrise": rise,
				"sunset":  set,
			},
		})
	}
}

func TestFetch_duringDay_returnsDayScene(t *testing.T) {
	rise := "2026-08-02T06:00:00+00:00"
	set := "2026-08-02T22:00:00+00:00"
	apitest.Serve(t, &sunapi.APIURL, makeSunServer(t, rise, set))

	lines, err := Fetch(t.Context(), time.Now(), 37.7, -122.4)
	if err != nil {
		t.Fatalf("Fetch error: %v", err)
	}
	boardtest.Check(t, lines)
}

func TestFetch_apiError_returnsError(t *testing.T) {
	apitest.Serve(t, &sunapi.APIURL, apitest.Status(http.StatusInternalServerError))

	_, err := Fetch(t.Context(), time.Now(), 37.7, -122.4)
	if err == nil {
		t.Error("expected error when sunapi returns HTTP 500")
	}
}

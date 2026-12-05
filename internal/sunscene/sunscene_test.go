package sunscene

import (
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

func TestFetch_apiError_returnsError(t *testing.T) {
	apitest.Serve(t, &sunapi.APIURL, apitest.Status(http.StatusInternalServerError))

	_, err := Fetch(t.Context(), time.Date(2026, 8, 2, 12, 0, 0, 0, time.UTC), 37.7, -122.4)
	if err == nil {
		t.Error("expected error when sunapi returns HTTP 500")
	}
}

// serveDays answers each sun API request with the sunrise and sunset for the
// requested date, or fails for dates it does not know.
func serveDays(t *testing.T, days map[string][2]time.Time) {
	apitest.Serve(t, &sunapi.APIURL, func(w http.ResponseWriter, r *http.Request) {
		d, ok := days[r.URL.Query().Get("date")]
		if !ok {
			http.Error(w, "unknown date", http.StatusNotFound)
			return
		}
		apitest.JSON(map[string]any{
			"status":  "OK",
			"results": map[string]string{"sunrise": d[0].Format(time.RFC3339), "sunset": d[1].Format(time.RFC3339)},
		})(w, r)
	})
}

func TestFetchScene(t *testing.T) {
	at := func(day, hour int) time.Time { return time.Date(2026, 8, day, hour, 0, 0, 0, time.UTC) }
	// Sunrise at 6 and sunset at 18 every day: 12-hour days and nights.
	days := map[string][2]time.Time{
		"2026-08-01": {at(1, 6), at(1, 18)},
		"2026-08-02": {at(2, 6), at(2, 18)},
		"2026-08-03": {at(3, 6), at(3, 18)},
	}
	tests := []struct {
		name  string
		now   time.Time
		known []string // dates the fake API answers
		want  [3]string
	}{
		{"midday", at(2, 12), []string{"2026-08-02"}, renderDay(0.5)},
		{"before dawn", at(2, 3), []string{"2026-08-01", "2026-08-02"}, renderNight(0.75)},
		{"evening", at(2, 21), []string{"2026-08-02", "2026-08-03"}, renderNight(0.25)},
		{"evening, tomorrow unknown", at(2, 21), []string{"2026-08-02"}, renderNight(0.5)},
		{"before dawn, yesterday unknown", at(2, 3), []string{"2026-08-02"}, renderNight(0.5)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			known := map[string][2]time.Time{}
			for _, d := range tt.known {
				known[d] = days[d]
			}
			serveDays(t, known)
			got, err := Fetch(t.Context(), tt.now, 37.7, -122.4)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("Fetch = %q, want %q", got, tt.want)
			}
		})
	}
}

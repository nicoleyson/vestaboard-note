package discogs

import (
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/apitest"
	"github.com/nicoleyson/vestaboard-note/internal/layout"
	"github.com/nicoleyson/vestaboard-note/internal/openmeteo"
)

func TestCleanArtistName(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"The Beatles (2)", "The Beatles"},
		{"Miles Davis", "Miles Davis"},
		{"Prince (3)", "Prince"},
		{"", ""},
		{"Band (no closing paren", "Band"},
	}
	for _, tc := range cases {
		got := cleanArtistName(tc.input)
		if got != tc.want {
			t.Errorf("cleanArtistName(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestScoreRecord(t *testing.T) {
	tests := []struct {
		name               string
		r                  record
		weather, timeOfDay []string
		slot               timeSlot
		want               int
	}{
		{"base", record{artist: "X", title: "Y"}, nil, nil, morning, 1},
		{"weather style", record{styles: []string{"Jazz"}}, []string{"jazz"}, nil, morning, 3},
		{"time style", record{styles: []string{"Ambient"}}, nil, []string{"Ambient"}, morning, 2},
		{"title", record{title: "Morning Light"}, nil, nil, morning, 4},
		{"all", record{title: "Night Train", styles: []string{"Blues", "Jazz"}}, []string{"Blues"}, []string{"Jazz"}, night, 7},
	}
	for _, tt := range tests {
		if got := scoreRecord(tt.r, tt.weather, tt.timeOfDay, tt.slot); got != tt.want {
			t.Errorf("%s: scoreRecord = %d, want %d", tt.name, got, tt.want)
		}
	}
}

func TestWeightedPick_singleRecord(t *testing.T) {
	records := []record{{artist: "Solo", title: "One"}}
	scores := []int{5}
	got := weightedPick(records, scores)
	if got.artist != "Solo" {
		t.Errorf("single record: want Solo, got %q", got.artist)
	}
}

func TestWeightedPick_allSameScore(t *testing.T) {
	records := []record{
		{artist: "A"}, {artist: "B"}, {artist: "C"},
	}
	scores := []int{1, 1, 1}
	seen := map[string]bool{}
	for i := 0; i < 30; i++ {
		got := weightedPick(records, scores)
		seen[got.artist] = true
	}
	if len(seen) < 2 {
		t.Error("expected distribution across records with equal scores")
	}
}

func TestWeightedPick_highScoreDominates(t *testing.T) {
	records := []record{{artist: "Rare"}, {artist: "Common"}}
	scores := []int{1, 99}
	commonCount := 0
	for i := 0; i < 100; i++ {
		if weightedPick(records, scores).artist == "Common" {
			commonCount++
		}
	}
	if commonCount < 80 {
		t.Errorf("high-score record should dominate: got %d/100", commonCount)
	}
}

// release is one collection entry as the Discogs API returns it.
func release(artist, title string, styles ...string) map[string]any {
	return map[string]any{"basic_information": map[string]any{
		"title":   title,
		"artists": []map[string]string{{"name": artist}},
		"styles":  styles,
	}}
}

// serveCollection serves the given pages of releases.
func serveCollection(t *testing.T, pages ...[]map[string]any) {
	apitest.Serve(t, &apiBase, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Discogs token=token" {
			t.Errorf("Authorization = %q", got)
		}
		page, err := strconv.Atoi(r.URL.Query().Get("page"))
		if err != nil || page < 1 || page > len(pages) {
			t.Errorf("bad page %q", r.URL.Query().Get("page"))
			return
		}
		apitest.JSON(map[string]any{
			"pagination": map[string]int{"pages": len(pages)},
			"releases":   pages[page-1],
		})(w, r)
	})
}

func serveWeather(t *testing.T, code int) {
	apitest.Serve(t, &openmeteo.ForecastURL, apitest.JSON(map[string]any{"current": map[string]int{"weather_code": code}}))
}

func TestFetchCollection(t *testing.T) {
	serveCollection(t,
		[]map[string]any{release("The Beatles (2)", "Abbey Road", "Pop Rock")},
		[]map[string]any{release("Miles Davis", "Kind of Blue", "Modal")},
	)
	records, err := fetchCollection(t.Context(), "user", "token")
	if err != nil {
		t.Fatal(err)
	}
	want := []record{
		{artist: "The Beatles", title: "Abbey Road", styles: []string{"Pop Rock"}},
		{artist: "Miles Davis", title: "Kind of Blue", styles: []string{"Modal"}},
	}
	if len(records) != len(want) {
		t.Fatalf("got %d records, want %d", len(records), len(want))
	}
	for i := range want {
		if records[i].artist != want[i].artist || records[i].title != want[i].title || strings.Join(records[i].styles, ",") != strings.Join(want[i].styles, ",") {
			t.Errorf("record %d = %+v, want %+v", i, records[i], want[i])
		}
	}
}

func TestFetchCollectionError(t *testing.T) {
	apitest.Serve(t, &apiBase, apitest.Status(http.StatusForbidden))
	if _, err := fetchCollection(t.Context(), "user", "token"); err == nil || !strings.Contains(err.Error(), "403") {
		t.Errorf("err = %v, want an HTTP 403 error", err)
	}
}

func TestFetch(t *testing.T) {
	serveCollection(t, []map[string]any{release("Nina Simone", "Pastel Blues", "Soul")})
	serveWeather(t, 61) // rain
	evening := time.Date(2026, 10, 3, 18, 30, 0, 0, time.UTC)
	lines, err := Fetch(t.Context(), evening, "user", "token", 37.7, -122.4)
	if err != nil {
		t.Fatal(err)
	}
	want := [3]string{
		layout.Center("RAINY EVENING", layout.Cols),
		layout.PadRight("Nina Simone", layout.Cols),
		layout.PadRight("Pastel Blues", layout.Cols),
	}
	if lines != want {
		t.Errorf("Fetch = %q, want %q", lines, want)
	}
}

// Without the weather the pick still works, labelled for clear skies.
func TestFetchWithoutWeather(t *testing.T) {
	serveCollection(t, []map[string]any{release("Nina Simone", "Pastel Blues")})
	apitest.Serve(t, &openmeteo.ForecastURL, apitest.Status(http.StatusServiceUnavailable))
	lines, err := Fetch(t.Context(), time.Date(2026, 1, 10, 10, 0, 0, 0, time.UTC), "user", "token", 37.7, -122.4)
	if err != nil {
		t.Fatal(err)
	}
	if want := layout.Center("WINTER MORNING", layout.Cols); lines[0] != want {
		t.Errorf("row 1 = %q, want %q", lines[0], want)
	}
}

func TestFetchEmptyCollection(t *testing.T) {
	serveCollection(t, []map[string]any{})
	serveWeather(t, 0)
	if _, err := Fetch(t.Context(), time.Now(), "user", "token", 37.7, -122.4); err == nil || !strings.Contains(err.Error(), "empty") {
		t.Errorf("err = %v, want an empty-collection error", err)
	}
}

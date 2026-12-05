package holiday

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// fakeAPIs serves Nominatim and Nager responses for country and holidays
// (keyed by year) and points the package endpoints at it.
func fakeAPIs(t *testing.T, country string, byYear map[int][]nagerHoliday) {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/reverse", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("missing User-Agent")
		}
		fmt.Fprintf(w, `{"address":{"country_code":%q}}`, country)
	})
	mux.HandleFunc("/holidays/{year}/{code}", func(w http.ResponseWriter, r *http.Request) {
		var year int
		fmt.Sscan(r.PathValue("year"), &year)
		hs, ok := byYear[year]
		if !ok {
			http.Error(w, "no data", http.StatusNotFound)
			return
		}
		json.NewEncoder(w).Encode(hs)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	origN, origH := nominatimURL, nagerURL
	nominatimURL, nagerURL = srv.URL+"/reverse", srv.URL+"/holidays"
	t.Cleanup(func() { nominatimURL, nagerURL = origN, origH })
}

func day(s string) time.Time {
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return d
}

func TestFetchAt(t *testing.T) {
	data := map[int][]nagerHoliday{
		2026: {
			{Date: "2026-07-04", Name: "Independence Day"},
			{Date: "2026-12-25", Name: "Christmas Day"},
		},
		2027: {{Date: "2027-01-01", Name: "New Year's Day"}},
	}
	tests := []struct {
		name        string
		country     string
		now         string
		opts        Options
		wantTrivial bool
		wantRows    []string // substrings expected in rows 2 and 3
	}{
		{name: "public holiday today", country: "us", now: "2026-07-04", wantRows: []string{"INDEPENDENCE", "DAY"}},
		{name: "countdown", country: "us", now: "2026-12-20", wantTrivial: true, wantRows: []string{"CHRISTMAS DAY", "IN 5 DAYS"}},
		{name: "tomorrow", country: "us", now: "2026-12-24", wantTrivial: true, wantRows: []string{"CHRISTMAS DAY", "TOMORROW"}},
		{name: "rolls into next year", country: "us", now: "2026-12-28", wantTrivial: true, wantRows: []string{"NEW YEAR'S DAY", "IN 4 DAYS"}},
		{name: "excluded holiday counts down past it", country: "us", now: "2026-07-04", opts: Options{Exclude: []string{"independence"}}, wantTrivial: true, wantRows: []string{"CHRISTMAS DAY"}},
		{name: "custom observance", country: "us", now: "2026-03-03", opts: Options{Observances: []Observance{{Name: "Pi Eve", Date: "03-03"}}}, wantRows: []string{"PI EVE"}},
		{name: "US observance", country: "us", now: "2026-11-26", wantRows: []string{"THANKSGIVING"}},
		{name: "US observance outside US", country: "gb", now: "2026-11-26", wantTrivial: true, wantRows: []string{"CHRISTMAS DAY"}},
		{name: "global observance", country: "gb", now: "2026-10-31", wantRows: []string{"HALLOWEEN"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeAPIs(t, tt.country, data)
			lines, trivial, err := fetchAt(t.Context(), day(tt.now), 1, 1, tt.opts)
			if err != nil {
				t.Fatal(err)
			}
			if trivial != tt.wantTrivial {
				t.Errorf("trivial = %v, want %v", trivial, tt.wantTrivial)
			}
			rows := lines[1] + "|" + lines[2]
			for _, want := range tt.wantRows {
				if !strings.Contains(rows, want) {
					t.Errorf("rows %q missing %q", rows, want)
				}
			}
		})
	}
}

func TestFetchAtNoHolidaysLeft(t *testing.T) {
	fakeAPIs(t, "us", map[int][]nagerHoliday{2026: {}})
	lines, trivial, err := fetchAt(t.Context(), day("2026-12-30"), 1, 1, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !trivial || !strings.Contains(lines[1], "NO HOLIDAYS") {
		t.Errorf("got %q trivial=%v", lines, trivial)
	}
}

func TestFetchAtErrors(t *testing.T) {
	t.Run("no country", func(t *testing.T) {
		fakeAPIs(t, "", nil)
		if _, _, err := fetchAt(t.Context(), day("2026-05-05"), 1, 1, Options{}); err == nil {
			t.Error("expected error")
		}
	})
	t.Run("holiday API down", func(t *testing.T) {
		fakeAPIs(t, "us", nil)
		if _, _, err := fetchAt(t.Context(), day("2026-05-05"), 1, 1, Options{}); err == nil || !strings.Contains(err.Error(), "HTTP 404") {
			t.Errorf("err = %v", err)
		}
	})
}

func TestToday(t *testing.T) {
	fakeAPIs(t, "us", map[int][]nagerHoliday{2026: {{Date: "2026-07-04", Name: "Independence Day"}}})
	tests := []struct {
		now  string
		opts Options
		want string
	}{
		{"2026-07-04", Options{}, "Independence Day"},
		{"2026-07-05", Options{}, ""},
		{"2026-10-31", Options{}, "Halloween"},
		{"2026-02-14", Options{}, "Valentine's Day"},
		{"2026-03-03", Options{Observances: []Observance{{Name: "Pi Eve", Date: "03-03"}}}, "Pi Eve"},
		{"2026-07-04", Options{Exclude: []string{"independence"}}, ""},
	}
	for _, tt := range tests {
		l, err := lookupAt(t.Context(), day(tt.now), 1, 1, tt.opts)
		if err != nil || l.today != tt.want {
			t.Errorf("%s: today = %q, %v; want %q", tt.now, l.today, err, tt.want)
		}
	}
}

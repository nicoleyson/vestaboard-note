package suntime

import (
	"net/http"
	"testing"
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/apitest"
	"github.com/nicoleyson/vestaboard-note/internal/layout"
	"github.com/nicoleyson/vestaboard-note/internal/sunapi"
)

var pdt = time.FixedZone("PDT", -7*60*60)

// at is a time on Sunday 2 August 2026, Pacific time.
func at(hour, min int) time.Time { return time.Date(2026, 8, 2, hour, min, 0, 0, pdt) }

// serve answers successive sun API requests with each sunrise/sunset pair in
// turn and returns the request count.
func serve(t *testing.T, days ...[2]time.Time) *int {
	calls := 0
	apitest.Serve(t, &sunapi.APIURL, func(w http.ResponseWriter, r *http.Request) {
		d := days[min(calls, len(days)-1)]
		calls++
		apitest.JSON(map[string]any{
			"status":  "OK",
			"results": map[string]string{"sunrise": d[0].Format(time.RFC3339), "sunset": d[1].Format(time.RFC3339)},
		})(w, r)
	})
	return &calls
}

func TestFetch(t *testing.T) {
	today := [2]time.Time{at(6, 12), at(20, 5)}
	tomorrow := [2]time.Time{at(6, 13).AddDate(0, 0, 1), at(20, 4).AddDate(0, 0, 1)}
	tests := []struct {
		name  string
		now   time.Time
		want  [3]string
		calls int
	}{
		{"before sunrise", at(4, 0), layout.Card(layout.Yellow, "SUNRISE 6:12AM", "Sun Aug 2"), 1},
		{"daytime", at(12, 0), layout.Card(layout.Orange, "SUNSET 8:05PM", "Sun Aug 2"), 1},
		{"after sunset", at(22, 0), layout.Card(layout.Yellow, "SUNRISE 6:13AM", "Mon Aug 3"), 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := serve(t, today, tomorrow)
			lines, err := Fetch(t.Context(), tt.now, 37.7, -122.4)
			if err != nil {
				t.Fatal(err)
			}
			if lines != tt.want {
				t.Errorf("Fetch = %q, want %q", lines, tt.want)
			}
			if *calls != tt.calls {
				t.Errorf("made %d API calls, want %d", *calls, tt.calls)
			}
		})
	}
}

func TestFetchError(t *testing.T) {
	apitest.Serve(t, &sunapi.APIURL, apitest.Status(http.StatusInternalServerError))
	if _, err := Fetch(t.Context(), at(12, 0), 37.7, -122.4); err == nil {
		t.Error("want an error when the sun API fails")
	}
}

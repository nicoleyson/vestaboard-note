package onthisday

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/apitest"
	"github.com/nicoleyson/vestaboard-note/internal/layout"
)

func TestPickEvent_prefersOneRowFit(t *testing.T) {
	long := wikiEvent{Year: 1961, Text: "U.S. DEFENSE DEPT CREATES DARPA RESEARCH"}
	fits := wikiEvent{Year: 1903, Text: "First flight"}
	for range 20 {
		got, text := pickEvent([]wikiEvent{long, fits})
		if got.Year != 1903 || text != "First flight" {
			t.Fatalf("got %d %q, want the event that fits", got.Year, text)
		}
	}
}

func TestPickEvent_truncatesWhenNothingFits(t *testing.T) {
	long := wikiEvent{Year: 1961, Text: "U.S. DEFENSE DEPT CREATES DARPA RESEARCH"}
	_, text := pickEvent([]wikiEvent{long})
	if want := "U.S. DEFENSE D~"; text != want {
		t.Errorf("text = %q, want %q", text, want)
	}
}

var july4 = time.Date(2026, time.July, 4, 9, 0, 0, 0, time.UTC)

func serveEvents(t *testing.T, events ...map[string]any) {
	apitest.Serve(t, &apiURL, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/7/4" {
			t.Errorf("path = %q, want /7/4", r.URL.Path)
		}
		apitest.JSON(map[string]any{"events": events})(w, r)
	})
}

func TestFetch(t *testing.T) {
	serveEvents(t, map[string]any{"year": 1776, "text": "Independence"})
	lines, err := Fetch(t.Context(), july4)
	if err != nil {
		t.Fatal(err)
	}
	if want := layout.Centered("ON THIS DAY", "IN 1776", "Independence"); lines != want {
		t.Errorf("Fetch = %q, want %q", lines, want)
	}
}

func TestFetchErrors(t *testing.T) {
	t.Run("no events", func(t *testing.T) {
		serveEvents(t)
		if _, err := Fetch(t.Context(), july4); err == nil || !strings.Contains(err.Error(), "Jul 4") {
			t.Errorf("err = %v, want a no-events error for Jul 4", err)
		}
	})
	t.Run("HTTP error", func(t *testing.T) {
		apitest.Serve(t, &apiURL, apitest.Status(http.StatusNotFound))
		if _, err := Fetch(t.Context(), july4); err == nil {
			t.Error("want an error")
		}
	})
}

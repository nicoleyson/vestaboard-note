package onthisday

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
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

func TestFetch_success(t *testing.T) {
	body, _ := json.Marshal(map[string]any{
		"events": []map[string]any{
			{"year": 1969, "text": "Apollo 11 lands on the Moon"},
		},
	})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(body)
	}))
	defer srv.Close()

	old := apiURL
	// apiURL format has %d/%d, replace the whole base so fmt.Sprintf still works
	apiURL = srv.URL + "/%d/%d"
	defer func() { apiURL = old }()

	lines, err := Fetch(t.Context(), time.Now())
	if err != nil {
		t.Fatalf("Fetch error: %v", err)
	}
	for i, l := range lines {
		if len([]rune(l)) != 15 {
			t.Errorf("row %d len = %d, want 15: %q", i, len([]rune(l)), l)
		}
	}
	if !strings.Contains(lines[0], "ON THIS DAY") {
		t.Errorf("row 0 should contain ON THIS DAY, got %q", lines[0])
	}
}

func TestFetch_emptyEvents(t *testing.T) {
	body, _ := json.Marshal(map[string]any{
		"events": []map[string]any{},
	})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(body)
	}))
	defer srv.Close()

	old := apiURL
	apiURL = srv.URL + "/%d/%d"
	defer func() { apiURL = old }()

	_, err := Fetch(t.Context(), time.Now())
	if err == nil {
		t.Error("expected error for empty events response")
	}
}

func TestFetch_httpError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer srv.Close()

	old := apiURL
	apiURL = srv.URL + "/%d/%d"
	defer func() { apiURL = old }()

	_, err := Fetch(t.Context(), time.Now())
	if err == nil {
		t.Error("expected error for HTTP 404")
	}
}

func TestFetch_row3IsCentered(t *testing.T) {
	body, _ := json.Marshal(map[string]any{
		"events": []map[string]any{
			{"year": 1776, "text": "Hi"},
		},
	})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(body)
	}))
	defer srv.Close()

	old := apiURL
	apiURL = srv.URL + "/%d/%d"
	defer func() { apiURL = old }()

	lines, err := Fetch(t.Context(), time.Now())
	if err != nil {
		t.Fatalf("Fetch error: %v", err)
	}
	row3 := lines[2]
	if len([]rune(row3)) != 15 {
		t.Fatalf("row3 len = %d, want 15", len([]rune(row3)))
	}
	if !strings.HasPrefix(row3, " ") {
		t.Errorf("row3 should be centered (leading space for short text), got %q", row3)
	}
	if !strings.HasSuffix(strings.TrimRight(row3, " "), "HI") {
		t.Errorf("row3 should contain HI centered, got %q", row3)
	}
}

package calendar

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/boardtest"
	"github.com/nicoleyson/vestaboard-note/internal/layout"
)

func makeICal(entries []struct{ uid, summary, dtstart string }) string {
	var sb strings.Builder
	sb.WriteString("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//test//test//EN\r\n")
	for _, e := range entries {
		t, err := time.Parse(time.RFC3339, e.dtstart)
		if err != nil {
			panic(fmt.Sprintf("bad dtstart %q: %v", e.dtstart, err))
		}
		sb.WriteString("BEGIN:VEVENT\r\n")
		fmt.Fprintf(&sb, "UID:%s\r\n", e.uid)
		fmt.Fprintf(&sb, "SUMMARY:%s\r\n", e.summary)
		fmt.Fprintf(&sb, "DTSTART:%s\r\n", t.UTC().Format("20060102T150405Z"))
		sb.WriteString("END:VEVENT\r\n")
	}
	sb.WriteString("END:VCALENDAR\r\n")
	return sb.String()
}

func serveICal(t *testing.T, body string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/calendar")
		fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestFetch_noEvents_returnsNoEventsMessage(t *testing.T) {
	past := time.Now().Add(-48 * time.Hour).UTC().Format(time.RFC3339)
	ical := makeICal([]struct{ uid, summary, dtstart string }{
		{"uid1", "Old Meeting", past},
	})
	srv := serveICal(t, ical)

	lines, err := Fetch(t.Context(), time.Now(), []string{srv.URL})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	combined := strings.Join(lines[:], " ")
	if !strings.Contains(combined, "NO EVENTS") {
		t.Errorf("expected NO EVENTS message, got: %v", lines)
	}
}

func TestFetch_upcomingEvent_rowLengths(t *testing.T) {
	future := time.Now().Add(2 * time.Hour).UTC().Format(time.RFC3339)
	ical := makeICal([]struct{ uid, summary, dtstart string }{
		{"uid1", "Team Standup", future},
	})
	srv := serveICal(t, ical)

	lines, err := Fetch(t.Context(), time.Now(), []string{srv.URL})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	boardtest.Check(t, lines)
}

func TestFetch_upcomingEvent_row3ContainsSummary(t *testing.T) {
	future := time.Now().Add(2 * time.Hour).UTC().Format(time.RFC3339)
	ical := makeICal([]struct{ uid, summary, dtstart string }{
		{"uid1", "BOARD MEETING", future},
	})
	srv := serveICal(t, ical)

	lines, err := Fetch(t.Context(), time.Now(), []string{srv.URL})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(lines[2], "BOARD MEETING") {
		t.Errorf("row3 = %q, expected BOARD MEETING", lines[2])
	}
}

func TestFetch_allURLsFail_returnsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	srv.Close()

	_, err := Fetch(t.Context(), time.Now(), []string{srv.URL})
	if err == nil {
		t.Fatal("expected error when all URLs fail, got nil")
	}
}

func TestFetch_deduplicatesUID(t *testing.T) {
	future := time.Now().Add(2 * time.Hour).UTC().Format(time.RFC3339)
	ical := makeICal([]struct{ uid, summary, dtstart string }{
		{"uid-dupe", "DUPE EVENT", future},
	})
	srv1 := serveICal(t, ical)
	srv2 := serveICal(t, ical)

	lines, err := Fetch(t.Context(), time.Now(), []string{srv1.URL, srv2.URL})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(lines[2], "DUPE EVENT") {
		t.Errorf("row3 = %q, expected deduped event to still be shown", lines[2])
	}
}

func TestFetch_picksEarliestEvent(t *testing.T) {
	soon := time.Now().Add(1 * time.Hour).UTC().Format(time.RFC3339)
	later := time.Now().Add(5 * time.Hour).UTC().Format(time.RFC3339)
	ical := makeICal([]struct{ uid, summary, dtstart string }{
		{"uid-later", "FAR EVENT", later},
		{"uid-soon", "NEAR EVENT", soon},
	})
	srv := serveICal(t, ical)

	lines, err := Fetch(t.Context(), time.Now(), []string{srv.URL})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(lines[2], "NEAR EVENT") {
		t.Errorf("row3 = %q, expected nearest event NEAR EVENT", lines[2])
	}
}

func TestFetch_allDayEvent_todayIncluded(t *testing.T) {
	localNow := time.Now().In(time.Local)
	startOfLocalDay := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0, time.Local).UTC()
	ical := makeICal([]struct{ uid, summary, dtstart string }{
		{"uid-allday", "ALL DAY EVENT", startOfLocalDay.Format(time.RFC3339)},
	})
	srv := serveICal(t, ical)

	lines, err := Fetch(t.Context(), time.Now(), []string{srv.URL})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(lines[2], "ALL DAY EVENT") {
		t.Errorf("row3 = %q, expected all-day event to be included", lines[2])
	}
}

func TestFetch_summaryTruncatedTo15(t *testing.T) {
	future := time.Now().Add(2 * time.Hour).UTC().Format(time.RFC3339)
	longTitle := "THIS IS A VERY LONG CALENDAR EVENT TITLE THAT EXCEEDS FIFTEEN"
	ical := makeICal([]struct{ uid, summary, dtstart string }{
		{"uid1", longTitle, future},
	})
	srv := serveICal(t, ical)

	lines, err := Fetch(t.Context(), time.Now(), []string{srv.URL})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if layout.TileCount(lines[2]) != 15 {
		t.Errorf("row3 tile count = %d, want 15 (truncated): %q", layout.TileCount(lines[2]), lines[2])
	}
}

func TestFetch_singleURLNon200_returnsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer srv.Close()

	if _, err := Fetch(t.Context(), time.Now(), []string{srv.URL}); err == nil {
		t.Error("expected error when the only URL returns non-200")
	}
}

func TestFetch_oneURLFailsOtherEmpty_returnsError(t *testing.T) {
	emptySrv := serveICal(t, makeICal(nil))
	badSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "gone", http.StatusGone)
	}))
	defer badSrv.Close()

	_, err := Fetch(t.Context(), time.Now(), []string{badSrv.URL, emptySrv.URL})
	if err == nil || !strings.Contains(err.Error(), "1 of 2") {
		t.Errorf("err = %v, want partial-failure error instead of NO EVENTS", err)
	}
}

func TestFetch_oneURLFailsOneSucceeds_showsEvent(t *testing.T) {
	future := time.Now().Add(1 * time.Hour).UTC().Format(time.RFC3339)
	ical := makeICal([]struct{ uid, summary, dtstart string }{
		{"uid1", "TEAM MEETING", future},
	})
	goodSrv := serveICal(t, ical)

	badSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "gone", http.StatusGone)
	}))
	defer badSrv.Close()

	lines, err := Fetch(t.Context(), time.Now(), []string{badSrv.URL, goodSrv.URL})
	if err != nil {
		t.Fatalf("unexpected error when one URL succeeds: %v", err)
	}
	combined := strings.Join(lines[:], " ")
	if !strings.Contains(combined, "TEAM MEETING") {
		t.Errorf("expected TEAM MEETING in output, got: %v", lines)
	}
}

func TestFetch_errorsDoNotLeakFeedURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusForbidden)
	}))
	defer srv.Close()
	secret := srv.URL + "/private-SECRETTOKEN/basic.ics"
	dead := "http://127.0.0.1:1/private-OTHERSECRET/basic.ics"

	_, err := Fetch(t.Context(), time.Now(), []string{secret, dead})
	if err == nil {
		t.Fatal("expected error")
	}
	for _, leak := range []string{"SECRETTOKEN", "OTHERSECRET", "basic.ics"} {
		if strings.Contains(err.Error(), leak) {
			t.Errorf("error leaks %q: %v", leak, err)
		}
	}
	if !strings.Contains(err.Error(), "feed 1: HTTP 403") {
		t.Errorf("err = %v, want feed number and status", err)
	}
}

// Events show in now's timezone, whatever the machine's is.
func TestFetchUsesNowLocation(t *testing.T) {
	la, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		t.Skip(err)
	}
	srv := serveICal(t, makeICal([]struct{ uid, summary, dtstart string }{
		{"uid1", "Dinner", "2026-06-22T04:00:00Z"}, // 9pm Sunday in Los Angeles
	}))
	now := time.Date(2026, 6, 21, 18, 0, 0, 0, la)
	lines, err := Fetch(t.Context(), now, []string{srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	if want := layout.Centered("Sun 6/21", "9:00PM", "Dinner"); lines != want {
		t.Errorf("Fetch = %q, want %q", lines, want)
	}
}

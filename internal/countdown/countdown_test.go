package countdown

import (
	"strings"
	"testing"
	"time"
)

func checkRows(t *testing.T, lines [3]string) {
	t.Helper()
	for i, l := range lines {
		if len([]rune(l)) != 15 {
			t.Errorf("row %d wrong length %d: %q", i, len([]rune(l)), l)
		}
	}
}

func TestFormat_inDays(t *testing.T) {
	now := time.Date(2025, 6, 1, 12, 0, 0, 0, time.UTC)
	events := []Event{
		{Label: "VACATION", Date: time.Date(2025, 7, 4, 0, 0, 0, 0, time.UTC)},
	}
	lines := Format(events, now)
	checkRows(t, lines)

	wantR1 := "   COUNTDOWN   "
	if lines[0] != wantR1 {
		t.Errorf("row1: got %q, want %q", lines[0], wantR1)
	}
	wantR2 := "   VACATION    "
	if lines[1] != wantR2 {
		t.Errorf("row2: got %q, want %q", lines[1], wantR2)
	}
	// Jun 1 12:00 → Jul 4 00:00 = 32.5 hours → ceil = 33 days
	wantR3 := "  IN 33 DAYS   "
	if lines[2] != wantR3 {
		t.Errorf("row3: got %q, want %q", lines[2], wantR3)
	}
}

func TestFormat_today(t *testing.T) {
	// Event is at midnight; now is later the same day.
	now := time.Date(2025, 7, 4, 6, 0, 0, 0, time.UTC)
	events := []Event{
		{Label: "VACATION", Date: time.Date(2025, 7, 4, 0, 0, 0, 0, time.UTC)},
	}
	lines := Format(events, now)
	checkRows(t, lines)

	wantR3 := "     TODAY     "
	if lines[2] != wantR3 {
		t.Errorf("row3: got %q, want %q", lines[2], wantR3)
	}
}

func TestFormat_tomorrow(t *testing.T) {
	now := time.Date(2025, 7, 3, 12, 0, 0, 0, time.UTC)
	events := []Event{
		{Label: "VACATION", Date: time.Date(2025, 7, 4, 12, 0, 0, 0, time.UTC)},
	}
	lines := Format(events, now)
	checkRows(t, lines)

	wantR3 := "   TOMORROW    "
	if lines[2] != wantR3 {
		t.Errorf("row3: got %q, want %q", lines[2], wantR3)
	}
}

func TestFormat_daysAgo(t *testing.T) {
	now := time.Date(2025, 7, 10, 12, 0, 0, 0, time.UTC)
	events := []Event{
		{Label: "BIRTHDAY", Date: time.Date(2025, 7, 4, 0, 0, 0, 0, time.UTC)},
	}
	lines := Format(events, now)
	checkRows(t, lines)

	// Jul 4 00:00 → Jul 10 12:00 = -156 hours → ceil(-156/24) = -6 → 6 DAYS AGO
	wantR3 := "  6 DAYS AGO   "
	if lines[2] != wantR3 {
		t.Errorf("row3: got %q, want %q", lines[2], wantR3)
	}
}

func TestFormat_empty(t *testing.T) {
	lines := Format(nil, time.Now())
	checkRows(t, lines)

	found := false
	for _, l := range lines {
		if l == "   NO EVENTS   " {
			found = true
		}
	}
	if !found {
		t.Errorf("empty events: expected NO EVENTS row, got %q %q %q", lines[0], lines[1], lines[2])
	}
}

func TestFormat_nearestPicked(t *testing.T) {
	now := time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC)
	events := []Event{
		{Label: "FAR", Date: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
		{Label: "NEAR", Date: time.Date(2025, 7, 10, 0, 0, 0, 0, time.UTC)},
	}
	lines := Format(events, now)
	checkRows(t, lines)

	found := false
	for _, l := range lines {
		if strings.Contains(l, "NEAR") {
			found = true
		}
	}
	if !found {
		t.Errorf("nearest event not picked: got %q %q %q", lines[0], lines[1], lines[2])
	}
}

func TestFormat_prefersFutureOverPast(t *testing.T) {
	now := time.Date(2025, 7, 10, 12, 0, 0, 0, time.UTC)
	events := []Event{
		{Label: "PAST", Date: time.Date(2025, 7, 8, 12, 0, 0, 0, time.UTC)},
		{Label: "FUTURE", Date: time.Date(2025, 7, 15, 12, 0, 0, 0, time.UTC)},
	}
	lines := Format(events, now)
	checkRows(t, lines)

	found := false
	for _, l := range lines {
		if strings.Contains(l, "FUTURE") {
			found = true
		}
	}
	if !found {
		t.Errorf("future event not preferred over closer past event: got %q %q %q", lines[0], lines[1], lines[2])
	}
}

func TestFormat_todayWinsOverLaterEvent(t *testing.T) {
	now := time.Date(2025, 7, 4, 15, 0, 0, 0, time.UTC)
	events := []Event{
		{Label: "LATER", Date: time.Date(2025, 8, 1, 0, 0, 0, 0, time.UTC)},
		{Label: "PARTY", Date: time.Date(2025, 7, 4, 0, 0, 0, 0, time.UTC)},
	}
	lines := Format(events, now)
	if !strings.Contains(lines[1], "PARTY") || !strings.Contains(lines[2], "TODAY") {
		t.Errorf("got %q", lines)
	}
}

func TestFormat_mostRecentPast(t *testing.T) {
	now := time.Date(2025, 7, 10, 9, 0, 0, 0, time.UTC)
	events := []Event{
		{Label: "OLD", Date: time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC)},
		{Label: "RECENT", Date: time.Date(2025, 7, 9, 0, 0, 0, 0, time.UTC)},
	}
	lines := Format(events, now)
	if !strings.Contains(lines[1], "RECENT") || !strings.Contains(lines[2], "1 DAY AGO") {
		t.Errorf("got %q", lines)
	}
}

func TestDaysBetweenIgnoresTimeOfDayAndDST(t *testing.T) {
	la, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		t.Skip(err)
	}
	// Across the November DST change: 23:30 on Nov 1 to Nov 3 is 2 days.
	now := time.Date(2025, 11, 1, 23, 30, 0, 0, la)
	if got := daysBetween(now, time.Date(2025, 11, 3, 0, 0, 0, 0, time.UTC)); got != 2 {
		t.Errorf("daysBetween = %d, want 2", got)
	}
}

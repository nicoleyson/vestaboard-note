package season

import (
	"testing"
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/layout"
)

const (
	newYork = 40.7
	sydney  = -33.9
)

func date(month time.Month, day int) time.Time {
	return time.Date(2026, month, day, 12, 0, 0, 0, time.UTC)
}

func TestCurrent(t *testing.T) {
	tests := []struct {
		t            time.Time
		north, south Season
	}{
		{date(time.January, 15), Winter, Summer},
		{date(time.April, 1), Spring, Fall},
		{date(time.July, 15), Summer, Winter},
		{date(time.October, 1), Fall, Spring},
		{date(time.December, 25), Winter, Summer},
	}
	for _, tt := range tests {
		for lat, want := range map[float64]Season{newYork: tt.north, 0: tt.north, sydney: tt.south} {
			s, progress := Current(tt.t, lat)
			if s != want {
				t.Errorf("Current(%s, %v) = %v, want %v", tt.t.Format("Jan 2"), lat, s, want)
			}
			if progress < 0 || progress > 1 {
				t.Errorf("Current(%s, %v) progress = %v, want 0 to 1", tt.t.Format("Jan 2"), lat, progress)
			}
		}
	}
}

func TestFormat(t *testing.T) {
	bar := func(color int, label string) [3]string {
		return [3]string{layout.ColorRow(color), layout.Center(label, layout.Cols), layout.ColorRow(color)}
	}
	oct1 := date(time.October, 1)
	if got, want := Format(oct1, newYork), bar(layout.Orange, "9% INTO FALL"); got != want {
		t.Errorf("Format(Oct 1, New York) = %q, want %q", got, want)
	}
	if got, want := Format(oct1, sydney), bar(layout.Green, "9% INTO SPRING"); got != want {
		t.Errorf("Format(Oct 1, Sydney) = %q, want %q", got, want)
	}
}

// The last-day card shows for exactly the final 24 hours of a season.
func TestFormatLastDay(t *testing.T) {
	_, _, equinox := bounds(date(time.July, 1))
	tests := []struct {
		t    time.Time
		lat  float64
		want [3]string
	}{
		{equinox.Add(-23 * time.Hour), newYork, layout.Card(layout.Yellow, "LAST DAY", "OF SUMMER")},
		{equinox.Add(-23 * time.Hour), sydney, layout.Card(layout.White, "LAST DAY", "OF WINTER")},
		{equinox.Add(-time.Minute), newYork, layout.Card(layout.Yellow, "LAST DAY", "OF SUMMER")},
	}
	for _, tt := range tests {
		if got := Format(tt.t, tt.lat); got != tt.want {
			t.Errorf("Format(%v, %v) = %q, want %q", tt.t, tt.lat, got, tt.want)
		}
	}
	if got := Format(equinox.Add(-25*time.Hour), newYork); got[1] == layout.Center("LAST DAY", layout.Cols) {
		t.Error("25 hours before the equinox shows the last-day card")
	}
	if s, _ := Current(equinox, newYork); s != Fall {
		t.Errorf("Current(equinox) = %v, want FALL", s)
	}
}

func TestBoundsWrapYear(t *testing.T) {
	jan := time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC)
	s, from, to := bounds(jan)
	if s != Winter || from.Year() != 2026 || from.Month() != time.December || to.Month() != time.March {
		t.Errorf("bounds(%v) = %v %v %v, want WINTER from Dec 2026 to Mar 2027", jan, s, from, to)
	}
}

// Every label fits one row, even the longest season at 99%.
func TestProgressLabelFits(t *testing.T) {
	for s := Spring; s <= Winter; s++ {
		for _, p := range []float64{0, 0.5, 0.999, 1} {
			if label := progressLabel(s, p); len(label) > layout.Cols {
				t.Errorf("progressLabel(%v, %v) = %q, longer than a row", s, p, label)
			}
		}
	}
	if got := progressLabel(Fall, 0.44); got != "44% INTO FALL" {
		t.Errorf("progressLabel(FALL, 0.44) = %q, want 44%% INTO FALL", got)
	}
}

func TestString(t *testing.T) {
	want := []string{"SPRING", "SUMMER", "FALL", "WINTER"}
	for s := Spring; s <= Winter; s++ {
		if s.String() != want[s] {
			t.Errorf("Season(%d).String() = %q, want %q", s, s.String(), want[s])
		}
	}
}

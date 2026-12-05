package season

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"testing"
	"time"
)

var placeholderRe = regexp.MustCompile(`\{[0-9]+\}`)

// tileCount counts rendered tiles: each {N} placeholder is 1 tile, each other rune is 1 tile.
func tileCount(s string) int {
	rest := placeholderRe.ReplaceAllString(s, "X")
	return len([]rune(rest))
}

// formatWithProgress renders season s of 2026 at the given fraction through it.
func formatWithProgress(s Season, progress float64) [3]string {
	_, from, to := bounds(start(2026, s).Add(time.Hour))
	return Format(from.Add(time.Duration(float64(to.Sub(from)) * progress)))
}

func TestCurrentSpring(t *testing.T) {
	d := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	s, prog := Current(d)
	if s != Spring {
		t.Errorf("Apr 1 should be Spring, got %d", s)
	}
	if prog < 0 || prog > 1 {
		t.Errorf("progress out of range: %f", prog)
	}
}

func TestCurrentSummer(t *testing.T) {
	d := time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC)
	s, _ := Current(d)
	if s != Summer {
		t.Errorf("Jul 15 should be Summer, got %d", s)
	}
}

func TestCurrentFall(t *testing.T) {
	d := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	s, _ := Current(d)
	if s != Fall {
		t.Errorf("Oct 1 should be Fall, got %d", s)
	}
}

func TestCurrentWinter(t *testing.T) {
	d := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	s, _ := Current(d)
	if s != Winter {
		t.Errorf("Jan 15 should be Winter, got %d", s)
	}
}

func TestCurrentWinterDecember(t *testing.T) {
	d := time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)
	s, _ := Current(d)
	if s != Winter {
		t.Errorf("Dec 25 should be Winter, got %d", s)
	}
}

func TestFormatTileCount(t *testing.T) {
	dates := []time.Time{
		time.Date(2026, 3, 25, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 6, 25, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 9, 25, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC),
	}
	for _, d := range dates {
		lines := Format(d)
		for i, l := range lines {
			n := tileCount(l)
			if n != 15 {
				t.Errorf("%v row %d: got %d tiles, want 15: %q", d.Format("Jan 2"), i, n, l)
			}
		}
	}
}

func TestProgressLabel_midSeason(t *testing.T) {
	label := progressLabel(Fall, 0.44)
	if label != "44% INTO FALL" {
		t.Errorf("got %q, want %q", label, "44% INTO FALL")
	}
}

func TestProgressLabel_allSeasonsLessThan16(t *testing.T) {
	seasons := []Season{Spring, Summer, Fall, Winter}
	progs := []float64{0.01, 0.50, 0.98}
	for _, s := range seasons {
		for _, p := range progs {
			label := progressLabel(s, p)
			if len([]rune(label)) > 15 {
				t.Errorf("season=%d progress=%.2f label %q is %d runes, want ≤15", s, p, label, len([]rune(label)))
			}
			if label == "" {
				t.Errorf("season=%d progress=%.2f returned empty label", s, p)
			}
		}
	}
}

func TestFormat_lastDay_singleColorBar(t *testing.T) {
	seasons := []Season{Spring, Summer, Fall, Winter}
	for _, s := range seasons {
		lines := formatWithProgress(s, 0.999)
		if tileCount(lines[2]) != 15 {
			t.Errorf("season=%d last day row3: got %d tiles, want 15", s, tileCount(lines[2]))
		}
		if placeholderRe.FindString(lines[2]) != "" {
			t.Errorf("season=%d last day row3 should not be a color bar, got %q", s, lines[2])
		}
		if !strings.Contains(lines[1], "LAST DAY") {
			t.Errorf("season=%d last day row2 should contain LAST DAY, got %q", s, lines[1])
		}
		if !strings.Contains(lines[2], seasonData[s].name) {
			t.Errorf("season=%d last day row3 should contain season name, got %q", s, lines[2])
		}
	}
}

func TestFormat_normal_twoColorBars(t *testing.T) {
	lines := formatWithProgress(Fall, 0.44)
	if placeholderRe.FindString(lines[0]) == "" {
		t.Errorf("row0 should be a color bar, got %q", lines[0])
	}
	if placeholderRe.FindString(lines[2]) == "" {
		t.Errorf("row2 should be a color bar in normal mode, got %q", lines[2])
	}
}

func TestFormat_row2_centeredAndContainsProgress(t *testing.T) {
	dates := []time.Time{
		time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC),
	}
	for _, d := range dates {
		s, progress := Current(d)
		pct := min(int(math.Round(progress*100)), 99)
		lines := Format(d)
		row2 := lines[1]

		if len([]rune(row2)) != 15 {
			t.Errorf("%s row2 len=%d want 15: %q", d.Format("Jan 2"), len([]rune(row2)), row2)
		}
		wantPct := fmt.Sprintf("%d%%", pct)
		if !strings.Contains(row2, wantPct) {
			t.Errorf("%s row2 missing %q: %q", d.Format("Jan 2"), wantPct, row2)
		}
		if !strings.Contains(row2, seasonData[s].name) {
			t.Errorf("%s row2 missing season name %q: %q", d.Format("Jan 2"), seasonData[s].name, row2)
		}
		trimmed := strings.TrimSpace(row2)
		leftPad := strings.Index(row2, trimmed[:1])
		rightPad := 15 - leftPad - len([]rune(trimmed))
		if leftPad < rightPad-1 {
			t.Errorf("%s row2 not centered: leftPad=%d rightPad=%d %q", d.Format("Jan 2"), leftPad, rightPad, row2)
		}
	}
}

func TestFormatLastDayBoundary(t *testing.T) {
	_, _, end := bounds(time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC))
	if got := Format(end.Add(-23 * time.Hour)); !strings.Contains(got[1], "LAST DAY") {
		t.Errorf("23h before the equinox: row 2 = %q, want LAST DAY", got[1])
	}
	if got := Format(end.Add(-25 * time.Hour)); strings.Contains(got[1], "LAST DAY") {
		t.Errorf("25h before the equinox: row 2 = %q, want progress", got[1])
	}
	if s, _ := Current(end); s != Fall {
		t.Errorf("Current(equinox) = %d, want Fall", s)
	}
}

func TestBoundsWrapYear(t *testing.T) {
	jan := time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC)
	s, from, to := bounds(jan)
	if s != Winter || from.Year() != 2026 || from.Month() != time.December || to.Month() != time.March {
		t.Errorf("bounds(%v) = %d %v %v, want Winter from Dec 2026 to Mar 2027", jan, s, from, to)
	}
}

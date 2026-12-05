package moonphase

import (
	"testing"
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/boardtest"
	"github.com/nicoleyson/vestaboard-note/internal/layout"
)

func TestFormat_tileCount(t *testing.T) {
	// Use a known date: 2024-01-17 (known waxing gibbous, ~77% lit)
	ts := time.Date(2024, 1, 17, 12, 0, 0, 0, time.UTC)
	lines := Format(ts)
	boardtest.Check(t, lines)
}

func TestFormat_newMoon(t *testing.T) {
	// Reference new moon: 2000-01-06 18:14 UTC
	ts := time.Date(2000, 1, 6, 18, 14, 0, 0, time.UTC)
	p := calculate(ts)
	if p.name != "NEW MOON" {
		t.Errorf("got phase %q, want NEW MOON", p.name)
	}
	if p.illumination > 0.01 {
		t.Errorf("got illumination %.4f, want ~0", p.illumination)
	}
}

func TestFormat_fullMoon(t *testing.T) {
	// ~14.76 days after reference new moon = full moon
	ts := time.Date(2000, 1, 21, 0, 0, 0, 0, time.UTC)
	p := calculate(ts)
	if p.name != "FULL MOON" {
		t.Errorf("got phase %q, want FULL MOON", p.name)
	}
	if p.illumination < 0.95 {
		t.Errorf("got illumination %.4f, want ~1.0", p.illumination)
	}
}

func TestPhaseName(t *testing.T) {
	period := 29.53058867
	cases := []struct {
		frac float64
		want string
	}{
		{0.00, "NEW MOON"},
		{0.01, "NEW MOON"},
		{0.015, "NEW MOON"},
		{0.02, "WAX CRESCENT"},
		{0.10, "WAX CRESCENT"},
		{0.22, "WAX CRESCENT"},
		{0.23, "FIRST QUARTER"},
		{0.25, "FIRST QUARTER"},
		{0.269, "FIRST QUARTER"},
		{0.27, "WAX GIBBOUS"},
		{0.40, "WAX GIBBOUS"},
		{0.479, "WAX GIBBOUS"},
		{0.48, "FULL MOON"},
		{0.50, "FULL MOON"},
		{0.519, "FULL MOON"},
		{0.52, "WAN GIBBOUS"},
		{0.60, "WAN GIBBOUS"},
		{0.729, "WAN GIBBOUS"},
		{0.73, "LAST QUARTER"},
		{0.75, "LAST QUARTER"},
		{0.769, "LAST QUARTER"},
		{0.77, "WAN CRESCENT"},
		{0.90, "WAN CRESCENT"},
		{0.979, "WAN CRESCENT"},
		{0.98, "NEW MOON"},
		{0.999, "NEW MOON"},
	}
	for _, tc := range cases {
		cycle := tc.frac * period
		got := phaseName(cycle, period)
		if got != tc.want {
			t.Errorf("frac=%.3f: got %q, want %q", tc.frac, got, tc.want)
		}
	}
}

// A waxing moon is lit from the left, a waning one from the right.
func TestTileColor(t *testing.T) {
	var waxing, waning []int
	for i := range 4 {
		waxing = append(waxing, tileColor(i, 1, true))
		waning = append(waning, tileColor(layout.Cols-4+i, 1, false))
	}
	if waxing[0] != colorLit || waxing[1] != colorDark {
		t.Errorf("waxing tiles = %v, want lit then dark", waxing)
	}
	if waning[3] != colorLit || waning[2] != colorDark {
		t.Errorf("waning tiles = %v, want dark then lit at the right edge", waning)
	}
}

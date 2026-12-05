package pattern

import (
	"regexp"
	"testing"
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/layout"

	"github.com/nicoleyson/vestaboard-note/internal/holiday"

	"github.com/nicoleyson/vestaboard-note/internal/season"
)

var tileReC = regexp.MustCompile(`\{\d+\}|.`)

func countTilesC(s string) int {
	return len(tileReC.FindAllString(s, -1))
}

func assertCurrentLines(t *testing.T, name string, lines [3]string) {
	t.Helper()
	for i, line := range lines {
		n := countTilesC(line)
		if n != cols {
			t.Errorf("%s: row %d has %d tiles, want %d: %q", name, i, n, cols, line)
		}
	}
}

func TestStripesP_tileCounts(t *testing.T) {
	assertCurrentLines(t, "stripesP", stripesP([]int{layout.Red, layout.White}).Lines())
}

func TestCheckerP_tileCounts(t *testing.T) {
	assertCurrentLines(t, "checkerP", checkerP([]int{layout.Blue, layout.White}).Lines())
}

func TestBarsP_tileCounts(t *testing.T) {
	assertCurrentLines(t, "barsP", barsP([]int{layout.Green, layout.White, layout.Red}).Lines())
}

func TestFadeP_tileCounts(t *testing.T) {
	assertCurrentLines(t, "fadeP", fadeP([]int{layout.Yellow, layout.Orange, layout.Red}).Lines())
}

func TestDiagonalP_tileCounts(t *testing.T) {
	assertCurrentLines(t, "diagonalP", diagonalP([]int{layout.Blue, layout.Violet}).Lines())
}

func TestHeartsP_tileCounts(t *testing.T) {
	assertCurrentLines(t, "heartsP", heartsP([]int{layout.Red, layout.Heart, layout.White}).Lines())
}

func TestConfettiP_tileCounts(t *testing.T) {
	assertCurrentLines(t, "confettiP", confettiP([]int{layout.Red, layout.Yellow, layout.Green, layout.Blue, layout.Violet}).Lines())
}

func TestSparkleP_tileCounts(t *testing.T) {
	assertCurrentLines(t, "sparkleP", sparkleP([]int{layout.White, layout.Violet}).Lines())
}

func TestSparkleP_singleColor(t *testing.T) {
	assertCurrentLines(t, "sparkleP-single", sparkleP([]int{layout.White}).Lines())
}

func TestRainbowP_tileCounts(t *testing.T) {
	assertCurrentLines(t, "rainbowP", rainbowP([]int{layout.Violet, layout.Yellow, layout.Green}).Lines())
}

func TestPulseP_tileCounts(t *testing.T) {
	assertCurrentLines(t, "pulseP", pulseP([]int{layout.Blue, layout.White}).Lines())
}

func TestRenderWithTheme_allPatternNames(t *testing.T) {
	pal := []int{layout.Red, layout.White, layout.Blue}
	for _, name := range []string{
		"stripes", "checker", "bars", "fade", "diagonal",
		"hearts", "confetti", "sparkle", "rainbow", "pulse",
		"unknown_default",
	} {
		assertCurrentLines(t, "renderWithTheme/"+name, renderWithTheme(theme{palette: pal, patterns: []string{name}}))
	}
}

func TestThemeForProgress_bandCoverage(t *testing.T) {
	for _, s := range []season.Season{season.Spring, season.Summer, season.Fall, season.Winter} {
		for _, p := range []float64{0.1, 0.5, 0.9} {
			th := themeForProgress(s, p)
			if len(th.palette) == 0 || len(th.patterns) == 0 {
				t.Errorf("themeForProgress(season=%d, progress=%.1f): empty theme", s, p)
			}
		}
	}
}

func TestHolidayPatterns_coverEveryTheme(t *testing.T) {
	for kw, styles := range holidayPatterns {
		th, ok := holiday.ThemeFor(kw)
		if !ok || th.Keywords[0] != kw {
			t.Errorf("holidayPatterns key %q is not a holiday theme", kw)
			continue
		}
		assertCurrentLines(t, "holiday/"+kw, renderWithTheme(theme{palette: th.Palette, patterns: styles}))
	}
}

func TestCurrent(t *testing.T) {
	now := time.Date(2026, 4, 1, 12, 0, 0, 0, time.UTC)
	for _, name := range []string{"", "Christmas Day", "Spring Bank Holiday", "Halloween"} {
		assertCurrentLines(t, "Current/"+name, Current(now, name))
	}
}

func TestCurrent_everyHolidayTheme(t *testing.T) {
	for _, th := range holiday.Themes() {
		for _, kw := range th.Keywords {
			assertCurrentLines(t, "Current/"+kw, Current(time.Now(), kw))
		}
	}
}

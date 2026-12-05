package pattern

import (
	"testing"
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/boardtest"
	"github.com/nicoleyson/vestaboard-note/internal/holiday"
	"github.com/nicoleyson/vestaboard-note/internal/layout"
	"github.com/nicoleyson/vestaboard-note/internal/season"
)

func TestRenderWithThemeFallsBackToStripes(t *testing.T) {
	boardtest.Check(t, renderWithTheme(theme{palette: []int{layout.Red}, patterns: []string{"unknown"}}))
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
		boardtest.Check(t, renderWithTheme(theme{palette: th.Palette, patterns: styles}))
	}
}

func TestCurrent(t *testing.T) {
	now := time.Date(2026, 4, 1, 12, 0, 0, 0, time.UTC)
	for _, name := range []string{"", "Christmas Day", "Spring Bank Holiday", "Halloween"} {
		boardtest.Check(t, Current(now, 40.7, name))
	}
}

func TestCurrent_everyHolidayTheme(t *testing.T) {
	for _, th := range holiday.Themes() {
		for _, kw := range th.Keywords {
			boardtest.Check(t, Current(time.Now(), 40.7, kw))
		}
	}
}

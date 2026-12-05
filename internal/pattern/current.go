package pattern

import (
	"math/rand"
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/holiday"
	"github.com/nicoleyson/vestaboard-note/internal/layout"
	"github.com/nicoleyson/vestaboard-note/internal/season"
)

type theme struct {
	palette  []int
	patterns []string
}

var defaultHolidayPatterns = []string{"stripes", "bars", "checker"}

// holidayPatterns lists the pattern styles for each holiday theme, keyed
// by the theme's first keyword.
var holidayPatterns = map[string][]string{
	"CHRISTMAS":       {"checker", "stripes", "diagonal", "bars"},
	"LUNAR NEW YEAR":  {"stripes", "checker", "diagonal", "bars"},
	"NEW YEAR":        {"confetti", "rainbow", "sparkle"},
	"HALLOWEEN":       {"checker", "diagonal", "stripes"},
	"INDEPENDENCE":    {"stripes", "bars", "diagonal"},
	"THANKSGIVING":    {"fade", "diagonal", "stripes"},
	"EASTER":          {"checker", "confetti", "fade"},
	"VALENTINE":       {"hearts", "stripes", "checker"},
	"PATRICK":         {"stripes", "checker", "bars"},
	"DIWALI":          {"confetti", "sparkle", "rainbow"},
	"HANUKKAH":        {"stripes", "bars", "fade"},
	"EID":             {"stripes", "checker", "bars"},
	"LABOR":           {"stripes", "bars", "checker"},
	"MEMORIAL":        {"stripes", "bars"},
	"VETERANS":        {"stripes", "bars"},
	"MARTIN LUTHER":   {"stripes", "bars", "checker"},
	"PRESIDENTS":      {"stripes", "bars", "diagonal"},
	"GUY FAWKES":      {"checker", "diagonal", "stripes"},
	"BASTILLE":        {"stripes", "bars", "diagonal"},
	"ANZAC":           {"stripes", "bars", "checker"},
	"REMEMBRANCE":     {"stripes", "bars", "checker"},
	"ARMISTICE":       {"stripes", "bars", "checker"},
	"MIDSUMMER":       {"stripes", "fade", "bars"},
	"HOLI":            {"confetti", "rainbow", "stripes"},
	"NOWRUZ":          {"stripes", "fade", "bars"},
	"VESAK":           {"stripes", "bars", "fade"},
	"CARNIVAL":        {"confetti", "rainbow", "diagonal"},
	"BONFIRE":         {"checker", "diagonal", "stripes"},
	"LIBERATION":      {"stripes", "bars"},
	"FREEDOM":         {"stripes", "bars", "diagonal"},
	"CONSTITUTION":    {"stripes", "bars", "diagonal"},
	"REPUBLIC":        {"stripes", "bars", "diagonal"},
	"MOTHER":          {"hearts", "stripes", "fade"},
	"FATHER":          {"stripes", "bars", "checker"},
	"CHILDREN":        {"confetti", "rainbow", "stripes"},
	"JUNETEENTH":      {"stripes", "bars", "checker"},
	"KWANZAA":         {"stripes", "bars", "checker"},
	"ONAM":            {"stripes", "fade", "bars"},
	"SONGKRAN":        {"stripes", "checker", "fade"},
	"CHUSEOK":         {"fade", "stripes", "bars"},
	"OKTOBERFEST":     {"checker", "stripes", "bars"},
	"RAMADAN":         {"stripes", "fade", "bars"},
	"DAY OF THE DEAD": {"confetti", "sparkle", "checker"},
	"NOCHE BUENA":     {"checker", "stripes", "diagonal"},
	"AUSTRALIA":       {"stripes", "checker", "bars"},
	"CANADA":          {"stripes", "bars", "checker"},
}

var seasonThemes = map[season.Season][]theme{
	season.Spring: {
		{[]int{layout.Green, layout.White, layout.Yellow}, []string{"hearts", "fade", "stripes"}},
		{[]int{layout.Green, layout.Yellow, layout.Heart}, []string{"hearts", "confetti", "checker"}},
		{[]int{layout.Green, layout.White}, []string{"stripes", "bars", "fade"}},
	},
	season.Summer: {
		{[]int{layout.Yellow, layout.Orange}, []string{"fade", "rainbow", "bars"}},
		{[]int{layout.Yellow, layout.Orange, layout.Red}, []string{"stripes", "diagonal", "fade"}},
		{[]int{layout.Blue, layout.Yellow}, []string{"checker", "stripes", "diagonal"}},
	},
	season.Fall: {
		{[]int{layout.Orange, layout.Yellow}, []string{"fade", "diagonal", "stripes"}},
		{[]int{layout.Orange, layout.Red, layout.Yellow}, []string{"diagonal", "checker", "bars"}},
		{[]int{layout.Orange, layout.Black}, []string{"diagonal", "checker", "stripes"}},
	},
	season.Winter: {
		{[]int{layout.White, layout.Violet}, []string{"sparkle", "bars", "stripes"}},
		{[]int{layout.Blue, layout.White}, []string{"stripes", "checker", "fade"}},
		{[]int{layout.White, layout.Blue, layout.Violet}, []string{"sparkle", "fade", "diagonal"}},
	},
}

func themeForProgress(s season.Season, progress float64) theme {
	themes := seasonThemes[s]
	var idx int
	switch {
	case progress < 0.33:
		idx = 0
	case progress < 0.67:
		idx = 1
	default:
		idx = 2
	}
	return themes[idx]
}

func renderWithTheme(t theme) [3]string {
	g, ok := generators[t.patterns[rand.Intn(len(t.patterns))]]
	if !ok {
		g = generators["stripes"]
	}
	return g.draw(t.palette).Lines()
}

// Current renders a pattern themed for holidayName (as returned by
// holiday.Today), or for the season at now if there is no matching holiday
// theme.
func Current(now time.Time, holidayName string) [3]string {
	if t, ok := holiday.ThemeFor(holidayName); ok {
		styles, ok := holidayPatterns[t.Keywords[0]]
		if !ok {
			styles = defaultHolidayPatterns
		}
		return renderWithTheme(theme{palette: t.Palette, patterns: styles})
	}
	s, progress := season.Current(now)
	return renderWithTheme(themeForProgress(s, progress))
}

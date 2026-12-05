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
	patName := t.patterns[rand.Intn(len(t.patterns))]
	pal := t.palette
	var g grid
	switch patName {
	case "stripes":
		g = stripesP(pal)
	case "checker":
		g = checkerP(pal)
	case "bars":
		g = barsP(pal)
	case "fade":
		g = fadeP(pal)
	case "diagonal":
		g = diagonalP(pal)
	case "hearts":
		g = heartsP(pal)
	case "confetti":
		g = confettiP(pal)
	case "sparkle":
		g = sparkleP(pal)
	case "rainbow":
		g = rainbowP(pal)
	case "pulse":
		g = pulseP(pal)
	default:
		g = stripesP(pal)
	}
	return g.Lines()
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

func stripesP(pal []int) grid {
	var g grid
	width := 1 + rand.Intn(3)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			g[r][c] = pal[(c/width)%len(pal)]
		}
	}
	return g
}

func checkerP(pal []int) grid {
	var g grid
	size := 1 + rand.Intn(2)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			g[r][c] = pal[((r/size)+(c/size))%len(pal)]
		}
	}
	return g
}

func barsP(pal []int) grid {
	var g grid
	for r := 0; r < rows; r++ {
		c := pal[r%len(pal)]
		for col := 0; col < cols; col++ {
			g[r][col] = c
		}
	}
	return g
}

func fadeP(pal []int) grid {
	var g grid
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			idx := c * len(pal) / cols
			g[r][c] = pal[idx]
		}
	}
	return g
}

func diagonalP(pal []int) grid {
	var g grid
	width := 2 + rand.Intn(3)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			g[r][c] = pal[((r+c)/width)%len(pal)]
		}
	}
	return g
}

func heartsP(pal []int) grid {
	var g grid
	bg := pal[0]
	density := 3 + rand.Intn(5)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			g[r][c] = bg
		}
	}
	placed, attempts := 0, 0
	for placed < density && attempts < 100 {
		r := rand.Intn(rows)
		c := rand.Intn(cols)
		if g[r][c] == bg {
			g[r][c] = layout.Heart
			placed++
		}
		attempts++
	}
	return g
}

func confettiP(pal []int) grid {
	var g grid
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			g[r][c] = pal[rand.Intn(len(pal))]
		}
	}
	return g
}

func sparkleP(pal []int) grid {
	if len(pal) < 2 {
		return stripesP(pal)
	}
	var g grid
	bg := pal[len(pal)-1]
	density := 4 + rand.Intn(6)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			g[r][c] = bg
		}
	}
	placed, attempts := 0, 0
	for placed < density && attempts < 100 {
		r := rand.Intn(rows)
		c := rand.Intn(cols)
		if g[r][c] == bg {
			g[r][c] = pal[rand.Intn(len(pal)-1)]
			placed++
		}
		attempts++
	}
	return g
}

// rainbowP cycles through the palette left-to-right in stripes of width 3.
func rainbowP(pal []int) grid {
	var g grid
	offset := rand.Intn(len(pal))
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			g[r][c] = pal[(c/3+offset)%len(pal)]
		}
	}
	return g
}

func pulseP(pal []int) grid {
	var g grid
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			dist := abs(c - cols/2)
			ring := dist / 3
			g[r][c] = pal[ring%len(pal)]
		}
	}
	return g
}

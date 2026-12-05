// Package pattern generates decorative color-tile art.
package pattern

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/nicoleyson/vestaboard-note/internal/layout"
)

const (
	rows = layout.Rows
	cols = layout.Cols
)

type grid = layout.Codes

var brightColors = []int{layout.Red, layout.Orange, layout.Yellow, layout.Green, layout.Blue, layout.Violet}

var gradientPalettes = [][]int{
	{layout.Yellow, layout.Orange, layout.Red},
	{layout.Blue, layout.Violet, layout.Red},
	{layout.Green, layout.Blue, layout.Violet},
	{layout.Yellow, layout.Green, layout.Blue},
	{layout.Red, layout.Violet, layout.Blue},
	{layout.Orange, layout.Yellow, layout.Green},
}

// generator draws a pattern from a palette of tile codes.
type generator struct {
	draw func(pal []int) grid
	// palette picks colors when no theme supplies them.
	palette func() []int
}

var generators = map[string]generator{
	"stripes":  {stripes, func() []int { return distinctColors(2 + rand.Intn(3)) }},
	"checker":  {checker, func() []int { return distinctColors(2) }},
	"bars":     {bars, func() []int { return distinctColors(rows) }},
	"fade":     {fade, func() []int { return gradientPalettes[rand.Intn(len(gradientPalettes))] }},
	"diagonal": {diagonal, func() []int { return distinctColors(2) }},
	"hearts":   {hearts, func() []int { return distinctColors(1) }},
	"confetti": {confetti, confettiColors},
	"sparkle":  {sparkle, sparkleColors},
	"pulse":    {pulse, func() []int { return distinctColors(3) }},
	"rainbow":  {rainbow, func() []int { return brightColors }},
}

// Names lists the patterns Generate accepts.
var Names = []string{
	"stripes", "checker", "bars", "fade", "diagonal",
	"hearts", "confetti", "sparkle", "pulse", "rainbow",
}

// Generate renders the named pattern with random colors.
func Generate(name string) ([3]string, error) {
	g, ok := generators[name]
	if !ok {
		return [3]string{}, fmt.Errorf("unknown pattern %q (available: %s)", name, strings.Join(Names, ", "))
	}
	return g.draw(g.palette()).Lines(), nil
}

// Random renders a randomly chosen pattern.
func Random() [3]string {
	g := generators[Names[rand.Intn(len(Names))]]
	return g.draw(g.palette()).Lines()
}

// Palettes.

// distinctColors returns n different bright colors in random order.
func distinctColors(n int) []int {
	perm := rand.Perm(len(brightColors))
	pal := make([]int, n)
	for i := range pal {
		pal[i] = brightColors[perm[i]]
	}
	return pal
}

// confettiColors is every bright color plus the letters A-Z.
func confettiColors() []int {
	pal := append([]int(nil), brightColors...)
	for letter := 1; letter <= 26; letter++ {
		pal = append(pal, letter)
	}
	return pal
}

// sparkleColors puts bright sparks on a dark background (the last entry).
func sparkleColors() []int {
	bg := layout.Black
	if rand.Intn(2) == 0 {
		bg = layout.Violet
	}
	return []int{layout.Yellow, layout.White, layout.Orange, layout.Heart, bg}
}

// Generators.

// fill builds a grid by calling f for every tile.
func fill(f func(r, c int) int) grid {
	var g grid
	for r := range rows {
		for c := range cols {
			g[r][c] = f(r, c)
		}
	}
	return g
}

// scatter sets up to n random background tiles of g to colors from spark.
func scatter(g grid, bg, n int, spark func() int) grid {
	for placed, attempts := 0, 0; placed < n && attempts < 100; attempts++ {
		r, c := rand.Intn(rows), rand.Intn(cols)
		if g[r][c] == bg {
			g[r][c] = spark()
			placed++
		}
	}
	return g
}

func stripes(pal []int) grid {
	width := 1 + rand.Intn(3)
	return fill(func(_, c int) int { return pal[(c/width)%len(pal)] })
}

func checker(pal []int) grid {
	size := 1 + rand.Intn(2)
	return fill(func(r, c int) int { return pal[(r/size+c/size)%len(pal)] })
}

func bars(pal []int) grid {
	return fill(func(r, _ int) int { return pal[r%len(pal)] })
}

func fade(pal []int) grid {
	return fill(func(_, c int) int { return pal[c*len(pal)/cols] })
}

func diagonal(pal []int) grid {
	width := 2 + rand.Intn(3)
	return fill(func(r, c int) int { return pal[((r+c)/width)%len(pal)] })
}

// hearts scatters hearts over the first palette color.
func hearts(pal []int) grid {
	bg := pal[0]
	g := fill(func(int, int) int { return bg })
	return scatter(g, bg, 3+rand.Intn(5), func() int { return layout.Heart })
}

func confetti(pal []int) grid {
	return fill(func(int, int) int { return pal[rand.Intn(len(pal))] })
}

// sparkle scatters the other palette colors over the last one.
func sparkle(pal []int) grid {
	if len(pal) < 2 {
		return stripes(pal)
	}
	bg, sparks := pal[len(pal)-1], pal[:len(pal)-1]
	g := fill(func(int, int) int { return bg })
	return scatter(g, bg, 4+rand.Intn(6), func() int { return sparks[rand.Intn(len(sparks))] })
}

// pulse draws rings of color, three columns wide, out from the center.
func pulse(pal []int) grid {
	return fill(func(_, c int) int { return pal[(abs(c-cols/2)/3)%len(pal)] })
}

// rainbow cycles through the palette in stripes three columns wide.
func rainbow(pal []int) grid {
	offset := rand.Intn(len(pal))
	return fill(func(_, c int) int { return pal[(c/3+offset)%len(pal)] })
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

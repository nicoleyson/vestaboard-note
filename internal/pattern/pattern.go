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

var brightColors = []int{layout.Red, layout.Orange, layout.Yellow, layout.Green, layout.Blue, layout.Violet}

var gradientPalettes = [][]int{
	{layout.Yellow, layout.Orange, layout.Red},
	{layout.Blue, layout.Violet, layout.Red},
	{layout.Green, layout.Blue, layout.Violet},
	{layout.Yellow, layout.Green, layout.Blue},
	{layout.Red, layout.Violet, layout.Blue},
	{layout.Orange, layout.Yellow, layout.Green},
}

// Names lists the patterns Generate accepts.
var Names = []string{
	"stripes", "checker", "bars", "fade", "diagonal",
	"hearts", "confetti", "sparkle", "pulse", "rainbow",
}

type grid = layout.Codes

func pick(palette []int) int {
	return palette[rand.Intn(len(palette))]
}

func twoDistinct(palette []int) (int, int) {
	a := pick(palette)
	b := pick(palette)
	for b == a && len(palette) > 1 {
		b = pick(palette)
	}
	return a, b
}

func stripes() grid {
	var g grid
	numColors := 2 + rand.Intn(3)
	palette := make([]int, numColors)
	used := pick(brightColors)
	palette[0] = used
	for i := 1; i < numColors; i++ {
		c := pick(brightColors)
		for c == palette[i-1] {
			c = pick(brightColors)
		}
		palette[i] = c
	}
	width := 1 + rand.Intn(3)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			g[r][c] = palette[(c/width)%numColors]
		}
	}
	return g
}

func checker() grid {
	var g grid
	a, b := twoDistinct(brightColors)
	size := 1 + rand.Intn(2)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if ((r/size)+(c/size))%2 == 0 {
				g[r][c] = a
			} else {
				g[r][c] = b
			}
		}
	}
	return g
}

func bars() grid {
	var g grid
	colors := make([]int, rows)
	colors[0] = pick(brightColors)
	for i := 1; i < rows; i++ {
		c := pick(brightColors)
		for c == colors[i-1] {
			c = pick(brightColors)
		}
		colors[i] = c
	}
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			g[r][c] = colors[r]
		}
	}
	return g
}

func fade() grid {
	var g grid
	palette := gradientPalettes[rand.Intn(len(gradientPalettes))]
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			idx := c * len(palette) / cols
			g[r][c] = palette[idx]
		}
	}
	return g
}

func diagonal() grid {
	var g grid
	a, b := twoDistinct(brightColors)
	width := 2 + rand.Intn(3)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if ((r+c)/width)%2 == 0 {
				g[r][c] = a
			} else {
				g[r][c] = b
			}
		}
	}
	return g
}

func hearts() grid {
	var g grid
	bg := pick(brightColors)
	density := 3 + rand.Intn(5)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			g[r][c] = bg
		}
	}
	placed := 0
	attempts := 0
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

func confetti() grid {
	var g grid
	letters := []int{}
	for i := 1; i <= 26; i++ {
		letters = append(letters, i)
	}
	all := append(append([]int{}, brightColors...), letters...)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			g[r][c] = all[rand.Intn(len(all))]
		}
	}
	return g
}

func sparkle() grid {
	var g grid
	bg := layout.Black
	if rand.Intn(2) == 0 {
		bg = layout.Violet
	}
	density := 4 + rand.Intn(6)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			g[r][c] = bg
		}
	}
	placed := 0
	attempts := 0
	sparklePalette := []int{layout.Yellow, layout.White, layout.Orange, layout.Heart}
	for placed < density && attempts < 100 {
		r := rand.Intn(rows)
		c := rand.Intn(cols)
		if g[r][c] == bg {
			g[r][c] = sparklePalette[rand.Intn(len(sparklePalette))]
			placed++
		}
		attempts++
	}
	return g
}

func pulse() grid {
	var g grid
	center := pick(brightColors)
	mid := pick(brightColors)
	for mid == center {
		mid = pick(brightColors)
	}
	outer := pick(brightColors)
	for outer == center || outer == mid {
		outer = pick(brightColors)
	}
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			distFromCenter := abs(c - cols/2)
			switch {
			case distFromCenter <= 2:
				g[r][c] = center
			case distFromCenter <= 5:
				g[r][c] = mid
			default:
				g[r][c] = outer
			}
		}
	}
	return g
}

func rainbow() grid {
	var g grid
	spectrum := []int{layout.Red, layout.Orange, layout.Yellow, layout.Green, layout.Blue, layout.Violet}
	offset := rand.Intn(len(spectrum))
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			g[r][c] = spectrum[(c/3+offset)%len(spectrum)]
		}
	}
	return g
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// Generate renders the named pattern with a random palette.
func Generate(name string) ([3]string, error) {
	var g grid
	switch name {
	case "stripes":
		g = stripes()
	case "checker":
		g = checker()
	case "bars":
		g = bars()
	case "fade":
		g = fade()
	case "diagonal":
		g = diagonal()
	case "hearts":
		g = hearts()
	case "confetti":
		g = confetti()
	case "sparkle":
		g = sparkle()
	case "pulse":
		g = pulse()
	case "rainbow":
		g = rainbow()
	default:
		return [3]string{}, fmt.Errorf("unknown pattern %q — available: %s", name, strings.Join(Names, ", "))
	}
	return g.Lines(), nil
}

// Random renders a randomly chosen pattern.
func Random() [3]string {
	lines, _ := Generate(Names[rand.Intn(len(Names))])
	return lines
}

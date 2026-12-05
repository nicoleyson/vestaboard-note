// Package satellites reports notable satellites currently overhead.
package satellites

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/httpjson"
	"github.com/nicoleyson/vestaboard-note/internal/layout"
)

// apiURL is the overhead satellite API; overridden in tests.
var apiURL = "https://api.satlas.app/api/overhead"

// interesting categories to surface — exclude DEBRIS and STARLINK (hundreds, noisy)
var interestingCategories = map[string]bool{
	"OTHER":    true,
	"GPS":      true,
	"IRIDIUM":  true,
	"STATIONS": true, // ISS and other space stations
}

type satellite struct {
	Name         string  `json:"name"`
	Category     string  `json:"category"`
	ElevationDeg float64 `json:"elevation_deg"`
	Direction    string  `json:"direction"`
}

type overhead struct {
	Count      int         `json:"count"`
	Satellites []satellite `json:"satellites"`
}

// Fetch reports the most notable satellite overhead lat/lon. The bool is
// true when nothing interesting is overhead. Lookup failures are also
// reported as trivial so -skip-trivial jobs never fail noisily.
func Fetch(ctx context.Context, lat, lon float64) ([3]string, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	url := fmt.Sprintf("%s?latitude=%g&longitude=%g&min_elevation=10&limit=50", apiURL, lat, lon)
	var result overhead
	if err := httpjson.Get(ctx, url, &result); err != nil {
		return trivialResult(), true, nil
	}

	best := pickBest(result.Satellites)
	if best == nil {
		return trivialResult(), true, nil
	}

	name := cleanName(best.Name)
	row2 := layout.Center(name, layout.Cols)
	dir := best.Direction
	if runes := []rune(dir); len(runes) > 2 {
		dir = string(runes[:2])
	}
	row3 := layout.Center(fmt.Sprintf("%d DEG %s", int(best.ElevationDeg), dir), layout.Cols)

	colorCode := colorForCategory(best.Category)
	lines := [3]string{
		layout.ColorRow(colorCode),
		row2,
		row3,
	}
	return lines, false, nil
}

func pickBest(sats []satellite) *satellite {
	var best *satellite
	for i := range sats {
		s := &sats[i]
		if !interestingCategories[s.Category] {
			continue
		}
		if best == nil || s.ElevationDeg > best.ElevationDeg {
			best = s
		}
	}
	return best
}

// cleanName strips common suffixes like "(ZARYA)" and truncates to 15.
func cleanName(name string) string {
	if i := strings.Index(name, " ("); i > 0 {
		name = name[:i]
	}
	return layout.Truncate(strings.TrimSpace(name), layout.Cols)
}

func colorForCategory(cat string) int {
	switch cat {
	case "GPS":
		return 66 // green
	case "IRIDIUM":
		return 67 // blue
	default:
		return 68 // violet — ISS, weather sats, science sats
	}
}

func trivialResult() [3]string {
	lines := layout.Centered("", "NO SATELLITES", "OVERHEAD NOW")
	lines[0] = layout.ColorRow(70) // black
	return lines
}

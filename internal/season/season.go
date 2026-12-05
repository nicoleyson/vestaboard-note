// Package season computes the astronomical season and renders it with color.
package season

import (
	"fmt"
	"math"
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/layout"
)

// Season is an astronomical season.
type Season int

const (
	Spring Season = iota
	Summer
	Fall
	Winter
)

// String returns the season's name in capitals, such as "SPRING".
func (s Season) String() string { return seasonData[s].name }

type seasonInfo struct {
	color int
	name  string
}

var seasonData = [...]seasonInfo{
	Spring: {color: layout.Green, name: "SPRING"},
	Summer: {color: layout.Yellow, name: "SUMMER"},
	Fall:   {color: layout.Orange, name: "FALL"},
	Winter: {color: layout.White, name: "WINTER"},
}

// eventCoefficients are the mean equinox and solstice polynomials from
// Meeus, Astronomical Algorithms, table 27.b (years 2000-3000). Row i is
// the event that starts Season i: March equinox, June solstice, September
// equinox and December solstice.
var eventCoefficients = [4][5]float64{
	{2451623.80984, 365242.37404, 0.05169, -0.00411, -0.00057},
	{2451716.56767, 365241.62603, 0.00325, 0.00888, -0.00030},
	{2451810.21715, 365242.01767, -0.11575, 0.00337, 0.00078},
	{2451900.05952, 365242.74049, -0.06223, -0.00823, 0.00032},
}

// start returns when s begins in year, in UTC.
func start(year int, s Season) time.Time {
	y := float64(year-2000) / 1000
	jde, pow := 0.0, 1.0
	for _, c := range eventCoefficients[s] {
		jde += c * pow
		pow *= y
	}
	// Julian day 2440587.5 is the Unix epoch.
	return time.Unix(int64((jde-2440587.5)*86400), 0).UTC()
}

// bounds returns the season at t, north of the equator, and when it starts
// and ends.
func bounds(t time.Time) (s Season, from, to time.Time) {
	year := t.Year()
	// From last year's winter through this year's winter.
	edges := [...]time.Time{
		start(year-1, Winter),
		start(year, Spring), start(year, Summer), start(year, Fall), start(year, Winter),
		start(year+1, Spring),
	}
	i := 0
	for i < len(edges)-2 && !t.Before(edges[i+1]) {
		i++
	}
	return Season((i + 3) % 4), edges[i], edges[i+1]
}

// at returns the season at t and latitude lat and when it starts and ends.
// South of the equator the same equinoxes and solstices start the opposite
// season: the March equinox begins autumn.
func at(t time.Time, lat float64) (s Season, from, to time.Time) {
	s, from, to = bounds(t)
	if lat < 0 {
		s = (s + 2) % 4
	}
	return s, from, to
}

// Current returns the season at t and latitude lat, and how far through it t
// is, from 0 to 1.
func Current(t time.Time, lat float64) (Season, float64) {
	s, from, to := at(t, lat)
	progress := t.Sub(from).Hours() / to.Sub(from).Hours()
	return s, min(max(progress, 0), 1)
}

func progressLabel(s Season, progress float64) string {
	pct := min(int(math.Round(progress*100)), 99)
	return fmt.Sprintf("%d%% INTO %s", pct, seasonData[s].name)
}

// Format renders the season at t and latitude lat, or a last-day card in its
// final 24 hours.
func Format(t time.Time, lat float64) [3]string {
	s, from, to := at(t, lat)
	info := seasonData[s]
	if to.Sub(t) <= 24*time.Hour {
		return layout.Card(info.color, "LAST DAY", "OF "+info.name)
	}
	progress := t.Sub(from).Hours() / to.Sub(from).Hours()
	return [3]string{
		layout.ColorRow(info.color),
		layout.Center(progressLabel(s, progress), layout.Cols),
		layout.ColorRow(info.color),
	}
}

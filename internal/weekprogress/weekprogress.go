// Package weekprogress renders a progress bar for the current week.
package weekprogress

import (
	"math"
	"strings"
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/layout"
)

const cols = layout.Cols

// progress is how far t is through its Monday-to-Sunday week, from 0 to 1.
func progress(t time.Time) float64 {
	day := (int(t.Weekday()) + 6) % 7 // Monday = 0
	minutes := t.Hour()*60 + t.Minute()
	return (float64(day) + float64(minutes)/(24*60)) / 7
}

// progressBar is a row with the first elapsed tiles green, the rest white.
func progressBar(elapsed int) string {
	return strings.Repeat(layout.Tile(layout.Green), elapsed) + strings.Repeat(layout.Tile(layout.White), cols-elapsed)
}

// Format renders how far t is through its week.
func Format(t time.Time) [3]string {
	elapsed := min(max(int(math.Round(progress(t)*cols)), 0), cols)
	return [3]string{
		layout.ColorRow(layout.Green),
		layout.Center(t.Weekday().String(), cols),
		progressBar(elapsed),
	}
}

// Package tearoff renders a tear-off calendar page for today.
package tearoff

import (
	"strconv"
	"strings"
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/layout"
)

// binding is the calendar's red and yellow top edge.
var binding = layout.Tiles(
	layout.Red, layout.Red, layout.Red, layout.Yellow, layout.Yellow,
	layout.Red, layout.Red, layout.Red, layout.Red, layout.Red,
	layout.Yellow, layout.Yellow, layout.Red, layout.Red, layout.Red,
)

// Format renders a tear-off calendar page for t: the day of the month on a
// white page.
func Format(t time.Time) [3]string {
	day := strconv.Itoa(t.Day())
	pad := layout.Cols - len(day)
	paper := func(n int) string { return strings.Repeat(layout.Tile(layout.White), n) }
	return [3]string{binding, paper(pad/2) + day + paper(pad-pad/2), layout.ColorRow(layout.White)}
}

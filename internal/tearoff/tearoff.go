// Package tearoff renders a tear-off calendar page for today.
package tearoff

import (
	"fmt"
	"strings"
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/layout"
)

const (
	cols = 15
)

var row1Tiles = [cols]int{
	layout.Red, layout.Red, layout.Red, layout.Yellow, layout.Yellow,
	layout.Red, layout.Red, layout.Red, layout.Red, layout.Red,
	layout.Yellow, layout.Yellow, layout.Red, layout.Red, layout.Red,
}

// Format renders a tear-off calendar page for t.
func Format(t time.Time) [3]string {
	var r1 strings.Builder
	for _, code := range row1Tiles {
		fmt.Fprintf(&r1, "{%d}", code)
	}

	day := t.Day()
	dayStr := fmt.Sprintf("%d", day)
	padding := cols - len(dayStr)
	leftPad := padding / 2
	rightPad := padding - leftPad
	var r2 strings.Builder
	for i := 0; i < leftPad; i++ {
		fmt.Fprintf(&r2, "{%d}", layout.White)
	}
	r2.WriteString(dayStr)
	for i := 0; i < rightPad; i++ {
		fmt.Fprintf(&r2, "{%d}", layout.White)
	}

	var r3 strings.Builder
	for i := 0; i < cols; i++ {
		fmt.Fprintf(&r3, "{%d}", layout.White)
	}

	return [3]string{r1.String(), r2.String(), r3.String()}
}

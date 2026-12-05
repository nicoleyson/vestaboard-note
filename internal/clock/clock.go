// Package clock renders the current date and time.
package clock

import (
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/layout"
)

// Format renders the date and time of t.
func Format(t time.Time) [3]string {
	return [3]string{
		layout.Center(t.Format("Mon Jan 2"), layout.Cols),
		layout.Center(t.Format("3:04 PM"), layout.Cols),
		layout.Center(t.Format("2006"), layout.Cols),
	}
}

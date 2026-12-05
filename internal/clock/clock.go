// Package clock renders the current date and time.
package clock

import (
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/layout"
)

// Format renders the date and time of t.
func Format(t time.Time) [3]string {
	return layout.Centered(t.Format("Mon Jan 2"), t.Format("3:04 PM"), t.Format("2006"))
}

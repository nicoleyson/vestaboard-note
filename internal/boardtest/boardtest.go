// Package boardtest checks rendered boards in tests.
package boardtest

import (
	"testing"

	"github.com/nicoleyson/vestaboard-note/internal/layout"
)

// Check fails the test unless every row of lines is exactly one board width
// of tiles.
func Check(t testing.TB, lines [layout.Rows]string) {
	t.Helper()
	for i, line := range lines {
		if n := layout.TileCount(line); n != layout.Cols {
			t.Errorf("row %d has %d tiles, want %d: %q", i, n, layout.Cols, line)
		}
	}
}

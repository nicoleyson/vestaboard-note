// Package layout provides text and tile helpers for the 3x15 Vestaboard Note grid.
package layout

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// Codes for the board's color tiles, usable in text as "{N}" (see Tile).
const (
	Heart  = 62
	Red    = 63
	Orange = 64
	Yellow = 65
	Green  = 66
	Blue   = 67
	Violet = 68
	White  = 69
	Black  = 70
)

// Board dimensions in tiles.
const (
	Rows = 3
	Cols = 15
)

// Grid is the board as individual tiles; each cell is one character or a
// "{N}" color code.
type Grid [Rows][Cols]string

// Codes is the board as raw Vestaboard character codes (1-26 letters,
// 27-36 digits, 62-71 colors, ...).
type Codes [Rows][Cols]int

// Lines renders the codes as rows of text: letters and digits literally,
// every other code as "{N}".
func (g Codes) Lines() [Rows]string {
	var lines [Rows]string
	for r, row := range g {
		var b strings.Builder
		for _, code := range row {
			switch {
			case code >= 1 && code <= 26:
				b.WriteRune(rune('A' + code - 1))
			case code >= 27 && code <= 35:
				b.WriteRune(rune('1' + code - 27))
			case code == 36:
				b.WriteRune('0')
			default:
				fmt.Fprintf(&b, "{%d}", code)
			}
		}
		lines[r] = b.String()
	}
	return lines
}

// Lines joins each grid row into a string.
func (g Grid) Lines() [Rows]string {
	var lines [Rows]string
	for r := 0; r < Rows; r++ {
		var sb strings.Builder
		for c := 0; c < Cols; c++ {
			sb.WriteString(g[r][c])
		}
		lines[r] = sb.String()
	}
	return lines
}

// FromLines builds an upper-cased Grid from up to Rows lines, padding with
// spaces.
func FromLines(lines ...string) Grid {
	var g Grid
	for r := 0; r < Rows && r < len(lines); r++ {
		runes := []rune(strings.ToUpper(lines[r]))
		for c := 0; c < Cols; c++ {
			if c < len(runes) {
				g[r][c] = string(runes[c])
			} else {
				g[r][c] = " "
			}
		}
	}
	for r := len(lines); r < Rows; r++ {
		for c := 0; c < Cols; c++ {
			g[r][c] = " "
		}
	}
	return g
}

// Center upper-cases s and centers it in width columns, truncating if it
// does not fit.
func Center(s string, width int) string {
	runes := []rune(strings.ToUpper(s))
	if len(runes) >= width {
		return string(runes[:width])
	}
	total := width - len(runes)
	left := total / 2
	right := total - left
	return strings.Repeat(" ", left) + string(runes) + strings.Repeat(" ", right)
}

// Centered returns three rows, each centered across the full board width.
func Centered(row1, row2, row3 string) [Rows]string {
	return [Rows]string{Center(row1, Cols), Center(row2, Cols), Center(row3, Cols)}
}

// Card returns a solid color row above two centered rows of text.
func Card(color int, row2, row3 string) [Rows]string {
	return [Rows]string{ColorRow(color), Center(row2, Cols), Center(row3, Cols)}
}

// RelativeDays describes a day offset from today: TODAY, TOMORROW,
// IN 3 DAYS, 1 DAY AGO, 4 DAYS AGO.
func RelativeDays(n int) string {
	switch {
	case n == 0:
		return "TODAY"
	case n == 1:
		return "TOMORROW"
	case n > 1:
		return fmt.Sprintf("IN %d DAYS", n)
	case n == -1:
		return "1 DAY AGO"
	default:
		return fmt.Sprintf("%d DAYS AGO", -n)
	}
}

// PadRight pads s with spaces to width columns.
func PadRight(s string, width int) string {
	runes := []rune(strings.ToUpper(s))
	if len(runes) >= width {
		return string(runes[:width])
	}
	return string(runes) + strings.Repeat(" ", width-len(runes))
}

// Wrap splits text into lines of at most width columns on word boundaries.
func Wrap(text string, width int) []string {
	var (
		lines []string
		cur   []rune
	)
	flush := func() {
		if len(cur) > 0 {
			lines = append(lines, PadRight(string(cur), width))
			cur = cur[:0]
		}
	}
	for _, word := range strings.Fields(strings.ToUpper(text)) {
		w := []rune(word)
		if len(w) > width {
			// Hard-break words longer than a line, after the pending line.
			flush()
			for len(w) > width {
				lines = append(lines, string(w[:width]))
				w = w[width:]
			}
		}
		switch {
		case len(cur) == 0:
			cur = append(cur, w...)
		case len(cur)+1+len(w) <= width:
			cur = append(append(cur, ' '), w...)
		default:
			flush()
			cur = append(cur, w...)
		}
	}
	flush()
	return lines
}

// Truncate upper-cases s and shortens it to n columns, marking a cut with
// "~".
func Truncate(s string, n int) string {
	runes := []rune(strings.ToUpper(s))
	if len(runes) <= n {
		return string(runes)
	}
	if n <= 1 {
		return string(runes[:n])
	}
	return string(runes[:n-1]) + "~"
}

var shortcodeRe = regexp.MustCompile(`:[a-zA-Z_][a-zA-Z0-9_+-]*:`)

// StripEmoji removes emoji and :shortcodes: from s, mapping hearts to the
// board's heart tile.
func StripEmoji(s string) string {
	s = strings.ReplaceAll(s, "❤️", "{62}")
	s = strings.ReplaceAll(s, "❤", "{62}")

	s = shortcodeRe.ReplaceAllString(s, "")

	var b strings.Builder
	for _, r := range s {
		if unicode.Is(unicode.So, r) || unicode.Is(unicode.Sm, r) ||
			(r >= 0xFE00 && r <= 0xFE1F) ||
			(r >= 0x1F000 && r <= 0x1FFFF) ||
			(r >= 0x2600 && r <= 0x27BF) {
			continue
		}
		b.WriteRune(r)
	}
	return strings.TrimSpace(b.String())
}

// ColorRow returns a full row of the color tile code.
func ColorRow(code int) string {
	return Strip(code)
}

// Tile returns the "{N}" text for one tile code.
func Tile(code int) string {
	return "{" + strconv.Itoa(code) + "}"
}

// Strip returns a full row that repeats palette from the left edge.
func Strip(palette ...int) string {
	var b strings.Builder
	for c := range Cols {
		b.WriteString(Tile(palette[c%len(palette)]))
	}
	return b.String()
}

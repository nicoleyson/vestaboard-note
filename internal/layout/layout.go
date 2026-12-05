// Package layout provides text and tile helpers for the 3x15 Vestaboard Note grid.
package layout

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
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
	words := strings.Fields(strings.ToUpper(text))
	if len(words) == 0 {
		return nil
	}
	var lines []string
	current := ""
	for _, word := range words {
		wordRunes := []rune(word)
		for utf8.RuneCountInString(word) > width {
			space := width - utf8.RuneCountInString(current)
			if current != "" {
				space--
			}
			if space <= 0 {
				lines = append(lines, PadRight(current, width))
				current = ""
				space = width
			}
			lines = append(lines, PadRight(string(wordRunes[:space]), width))
			wordRunes = wordRunes[space:]
			word = string(wordRunes)
		}
		if word == "" {
			continue
		}
		if current == "" {
			current = word
		} else if utf8.RuneCountInString(current)+1+utf8.RuneCountInString(word) <= width {
			current += " " + word
		} else {
			lines = append(lines, PadRight(current, width))
			current = word
		}
	}
	if current != "" {
		lines = append(lines, PadRight(current, width))
	}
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

var shortcodeRe = regexp.MustCompile(`:[a-zA-Z0-9_+-]+:`)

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
	tile := fmt.Sprintf("{%d}", code)
	return strings.Repeat(tile, Cols)
}

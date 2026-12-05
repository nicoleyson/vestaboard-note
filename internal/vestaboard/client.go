// Package vestaboard is a client for the Vestaboard Cloud API.
package vestaboard

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var baseURL = "https://cloud.vestaboard.com"

const (
	rows = 3
	cols = 15
)

// Client sends messages to a Vestaboard through the Cloud API.
type Client struct {
	token string
	http  *http.Client
}

// New returns a Client authenticated with the Cloud API token.
func New(token string) *Client {
	return &Client{token: token, http: &http.Client{Timeout: 10 * time.Second}}
}

// charset maps characters to Vestaboard codes: a character's index is its
// code. '_' marks codes with no typeable character.
const charset = " ABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890!@#$()_-_+&=;:_'\"%,.__/?"

// charCode returns the Vestaboard code for r, or 0 (blank) if the board
// cannot show it.
func charCode(r rune) int {
	if r == '_' {
		return 0
	}
	return max(strings.IndexRune(charset, unicode.ToUpper(r)), 0)
}

func encodeLines(lines [rows]string) [rows][cols]int {
	var grid [rows][cols]int
	for r, line := range lines {
		var codes []int
		s := strings.ToUpper(line)
		for len(s) > 0 {
			if s[0] == '{' {
				end := strings.IndexByte(s, '}')
				if end > 1 {
					if n, err := strconv.Atoi(s[1:end]); err == nil {
						codes = append(codes, n)
						s = s[end+1:]
						continue
					}
				}
			}
			ru, size := utf8.DecodeRuneInString(s)
			codes = append(codes, charCode(ru))
			s = s[size:]
		}
		for c := 0; c < cols && c < len(codes); c++ {
			grid[r][c] = codes[c]
		}
	}
	return grid
}

// SendLines encodes three rows of text and "{N}" color codes and sends
// them to the board.
func (c *Client) SendLines(ctx context.Context, lines [rows]string) error {
	grid := encodeLines(lines)

	body, err := json.Marshal(map[string][rows][cols]int{"characters": grid})
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("X-Vestaboard-Token", c.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
		return fmt.Errorf("api %d: %s", resp.StatusCode, bytes.TrimSpace(msg))
	}
	return nil
}

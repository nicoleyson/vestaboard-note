package vestaboard

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCharCode(t *testing.T) {
	tests := []struct {
		r    rune
		want int
	}{
		{'A', 1},
		{'Z', 26},
		{'a', 1},
		{'z', 26},
		{' ', 0},
		{'1', 27},
		{'9', 35},
		{'0', 36},
		{'!', 37},
		{'.', 56},
		{'%', 54},
		{'?', 60},
		{'°', 0},
		{'€', 0},
	}
	for _, tt := range tests {
		got := charCode(tt.r)
		if got != tt.want {
			t.Errorf("charCode(%q) = %d, want %d", tt.r, got, tt.want)
		}
	}
}

func TestEncodeLines(t *testing.T) {
	lines := [3]string{"A", "", ""}
	grid := encodeLines(lines)
	if grid[0][0] != 1 {
		t.Errorf("encodeLines: grid[0][0] = %d, want 1 (A)", grid[0][0])
	}
	for c := 1; c < cols; c++ {
		if grid[0][c] != 0 {
			t.Errorf("encodeLines: grid[0][%d] = %d, want 0 (space)", c, grid[0][c])
		}
	}
}

func TestEncodeLinesDimensions(t *testing.T) {
	lines := [3]string{"HELLO", "WORLD", "12345"}
	grid := encodeLines(lines)
	if grid[0][0] != charCode('H') {
		t.Errorf("encodeLines: grid[0][0] = %d, want H (%d)", grid[0][0], charCode('H'))
	}
	if grid[1][0] != charCode('W') {
		t.Errorf("encodeLines: grid[1][0] = %d, want W (%d)", grid[1][0], charCode('W'))
	}
	if grid[2][0] != charCode('1') {
		t.Errorf("encodeLines: grid[2][0] = %d, want 1 (%d)", grid[2][0], charCode('1'))
	}
}

func TestEncodeLinesColorPlaceholder(t *testing.T) {
	lines := [3]string{"{67}{67}{67}", "", ""}
	grid := encodeLines(lines)
	for c := 0; c < 3; c++ {
		if grid[0][c] != 67 {
			t.Errorf("encodeLines: color placeholder grid[0][%d] = %d, want 67", c, grid[0][c])
		}
	}
}

func TestEncodeLinesFull(t *testing.T) {
	long := "ABCDEFGHIJKLMNO"
	lines := [3]string{long, "", ""}
	grid := encodeLines(lines)
	for c, r := range []rune(long) {
		want := charCode(r)
		if grid[0][c] != want {
			t.Errorf("encodeLines: grid[0][%d] = %d, want %d (%c)", c, grid[0][c], want, r)
		}
	}
}

func TestEncodeLinesTruncatesAt15(t *testing.T) {
	lines := [3]string{"ABCDEFGHIJKLMNOPQRSTU", "", ""}
	grid := encodeLines(lines)
	if grid[0][14] != charCode('O') {
		t.Errorf("encodeLines: col 14 = %d, want %d (O)", grid[0][14], charCode('O'))
	}
}

func TestSendLines_success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	old := baseURL
	baseURL = srv.URL
	defer func() { baseURL = old }()

	c := New("test-token")
	lines := [3]string{"HELLO", "WORLD", "12345"}
	if err := c.SendLines(t.Context(), lines); err != nil {
		t.Fatalf("SendLines error: %v", err)
	}
}

func TestSendLines_non2xxReturnsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	}))
	defer srv.Close()

	old := baseURL
	baseURL = srv.URL
	defer func() { baseURL = old }()

	c := New("bad-token")
	lines := [3]string{"A", "B", "C"}
	err := c.SendLines(t.Context(), lines)
	if err == nil {
		t.Error("expected error for HTTP 401")
	}
}

func TestCharCodeTable(t *testing.T) {
	want := map[rune]int{
		' ': 0, '0': 36, '!': 37, '@': 38, '#': 39, '$': 40, '(': 41, ')': 42,
		'-': 44, '+': 46, '&': 47, '=': 48, ';': 49, ':': 50, '\'': 52, '"': 53,
		'%': 54, ',': 55, '.': 56, '/': 59, '?': 60, '°': 0, '_': 0, '~': 0, 'é': 0,
	}
	for r := 'A'; r <= 'Z'; r++ {
		want[r] = int(r-'A') + 1
		want[r+('a'-'A')] = int(r-'A') + 1
	}
	for r := '1'; r <= '9'; r++ {
		want[r] = int(r-'1') + 27
	}
	for r, code := range want {
		if got := charCode(r); got != code {
			t.Errorf("charCode(%q) = %d, want %d", r, got, code)
		}
	}
}

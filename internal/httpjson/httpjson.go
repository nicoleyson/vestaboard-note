// Package httpjson fetches and decodes JSON over HTTP with the project's
// User-Agent and a bounded timeout.
package httpjson

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// UserAgent identifies the app to public APIs, several of which require it.
const UserAgent = "vestaboard-note/1.0 (https://github.com/nicoleyson/vestaboard-note)"

// DefaultTimeout bounds a request whose context has no deadline. Callers
// that need longer set their own deadline on ctx.
const DefaultTimeout = 10 * time.Second

// MaxBody bounds how much of a response is read, so a misbehaving server
// cannot exhaust memory. The largest real responses are a few hundred KB.
const MaxBody = 10 << 20

// ErrTooLarge reports a response body longer than MaxBody.
var ErrTooLarge = fmt.Errorf("response body exceeds %d bytes", MaxBody)

// LimitBody reads at most MaxBody bytes of r, then fails with ErrTooLarge.
func LimitBody(r io.Reader) io.Reader {
	return &limitedReader{r: r, n: MaxBody}
}

type limitedReader struct {
	r io.Reader
	n int64
}

func (l *limitedReader) Read(p []byte) (int, error) {
	if l.n <= 0 {
		// Probe one byte to tell a body of exactly MaxBody from a longer one.
		if n, _ := l.r.Read(make([]byte, 1)); n > 0 {
			return 0, ErrTooLarge
		}
		return 0, io.EOF
	}
	p = p[:min(int64(len(p)), l.n)]
	n, err := l.r.Read(p)
	l.n -= int64(n)
	return n, err
}

// StatusError reports a non-200 response.
type StatusError struct {
	Code int
	Body string // first part of the response body, for diagnostics
}

func (e *StatusError) Error() string {
	if e.Body == "" {
		return fmt.Sprintf("HTTP %d", e.Code)
	}
	return fmt.Sprintf("HTTP %d: %s", e.Code, e.Body)
}

// Get fetches url and decodes the JSON response body into target.
func Get(ctx context.Context, url string, target any) error {
	return GetWithHeader(ctx, url, nil, target)
}

// GetWithHeader is Get with extra request headers, e.g. Authorization.
func GetWithHeader(ctx context.Context, url string, header http.Header, target any) error {
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, DefaultTimeout)
		defer cancel()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	for k, v := range header {
		req.Header[k] = v
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 80))
		return &StatusError{Code: resp.StatusCode, Body: string(bytes.TrimSpace(body))}
	}
	if err := json.NewDecoder(LimitBody(resp.Body)).Decode(target); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}

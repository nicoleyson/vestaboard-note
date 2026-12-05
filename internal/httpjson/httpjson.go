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
	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}

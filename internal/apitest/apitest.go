// Package apitest serves canned API responses to tests.
package apitest

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Serve starts a server running h and points *endpoint at it until the test
// ends.
func Serve(t testing.TB, endpoint *string, h http.HandlerFunc) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(h)
	old := *endpoint
	*endpoint = srv.URL
	t.Cleanup(func() {
		*endpoint = old
		srv.Close()
	})
	return srv
}

// JSON responds with v encoded as JSON.
func JSON(v any) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(v)
	}
}

// Status responds with an HTTP error code.
func Status(code int) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, http.StatusText(code), code)
	}
}

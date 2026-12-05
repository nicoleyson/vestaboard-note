package sunapi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func serve(t *testing.T, status int, body string) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("date"); got != "2026-06-21" {
			t.Errorf("date = %q", got)
		}
		if r.URL.Query().Get("formatted") != "0" {
			t.Error("missing formatted=0")
		}
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)
	orig := APIURL
	APIURL = srv.URL
	t.Cleanup(func() { APIURL = orig })
}

var date = time.Date(2026, 6, 21, 12, 0, 0, 0, time.Local)

func TestFetchTimes(t *testing.T) {
	serve(t, http.StatusOK, `{"status":"OK","results":{"sunrise":"2026-06-21T09:25:00+00:00","sunset":"2026-06-22T00:31:00+00:00"}}`)
	rise, set, err := FetchTimes(t.Context(), 40.7, -74, date)
	if err != nil {
		t.Fatal(err)
	}
	if want := time.Date(2026, 6, 21, 9, 25, 0, 0, time.UTC); !rise.Equal(want) {
		t.Errorf("rise = %v, want %v", rise, want)
	}
	if want := time.Date(2026, 6, 22, 0, 31, 0, 0, time.UTC); !set.Equal(want) {
		t.Errorf("set = %v, want %v", set, want)
	}
}

func TestFetchTimesErrors(t *testing.T) {
	tests := []struct {
		name, body, want string
		status           int
	}{
		{"http error", ``, "HTTP 500", http.StatusInternalServerError},
		{"bad json", `{`, "unexpected EOF", http.StatusOK},
		{"api status", `{"status":"INVALID_REQUEST"}`, "INVALID_REQUEST", http.StatusOK},
		{"bad sunrise", `{"status":"OK","results":{"sunrise":"x","sunset":"2026-06-22T00:31:00+00:00"}}`, "parse sunrise", http.StatusOK},
		{"bad sunset", `{"status":"OK","results":{"sunrise":"2026-06-21T09:25:00+00:00","sunset":"x"}}`, "parse sunset", http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			serve(t, tt.status, tt.body)
			_, _, err := FetchTimes(t.Context(), 40.7, -74, date)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %v, want containing %q", err, tt.want)
			}
		})
	}
}

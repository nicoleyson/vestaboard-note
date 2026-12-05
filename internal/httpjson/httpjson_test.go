package httpjson

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGet(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != UserAgent {
			t.Errorf("User-Agent = %q", r.Header.Get("User-Agent"))
		}
		switch r.URL.Path {
		case "/auth":
			if r.Header.Get("Authorization") != "secret" {
				http.Error(w, "denied", http.StatusUnauthorized)
				return
			}
			w.Write([]byte(`{"n":7}`))
		case "/ok":
			w.Write([]byte(`{"n":42}`))
		case "/bad":
			w.Write([]byte(`{`))
		default:
			http.Error(w, "rate limited", http.StatusTooManyRequests)
		}
	}))
	defer srv.Close()
	ctx := context.Background()

	var v struct{ N int }
	if err := Get(ctx, srv.URL+"/ok", &v); err != nil || v.N != 42 {
		t.Errorf("ok: v=%+v err=%v", v, err)
	}
	if err := GetWithHeader(ctx, srv.URL+"/auth", http.Header{"Authorization": {"secret"}}, &v); err != nil || v.N != 7 {
		t.Errorf("auth: v=%+v err=%v", v, err)
	}
	if err := Get(ctx, srv.URL+"/bad", &v); err == nil {
		t.Error("bad json: expected error")
	}
	var se *StatusError
	err := Get(ctx, srv.URL+"/limit", &v)
	if !errors.As(err, &se) || se.Code != http.StatusTooManyRequests || se.Body != "rate limited" {
		t.Errorf("status: err = %v", err)
	}
	if err.Error() != "HTTP 429: rate limited" {
		t.Errorf("message = %q", err.Error())
	}
}

func TestLimitBody(t *testing.T) {
	tests := []struct {
		size    int
		wantErr error
	}{
		{0, nil},
		{MaxBody, nil},
		{MaxBody + 1, ErrTooLarge},
	}
	for _, tt := range tests {
		n, err := io.Copy(io.Discard, LimitBody(strings.NewReader(strings.Repeat("x", tt.size))))
		if !errors.Is(err, tt.wantErr) {
			t.Errorf("size %d: err = %v, want %v", tt.size, err, tt.wantErr)
		}
		if tt.wantErr == nil && n != int64(tt.size) {
			t.Errorf("size %d: read %d bytes", tt.size, n)
		}
	}
}

func TestGetRejectsHugeBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `"`)
		io.Copy(w, io.LimitReader(neverEnding('x'), MaxBody+1))
	}))
	defer srv.Close()
	var s string
	if err := Get(t.Context(), srv.URL, &s); !errors.Is(err, ErrTooLarge) {
		t.Errorf("Get = %v, want ErrTooLarge", err)
	}
}

type neverEnding byte

func (b neverEnding) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = byte(b)
	}
	return len(p), nil
}

package httpjson

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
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

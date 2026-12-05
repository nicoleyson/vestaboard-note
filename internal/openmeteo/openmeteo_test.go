package openmeteo

import (
	"net/http"
	"testing"

	"github.com/nicoleyson/vestaboard-note/internal/apitest"
)

type conditions struct {
	Temp     float64 `json:"temperature_2m"`
	Humidity int     `json:"relative_humidity_2m,omitempty"`
}

func TestCurrent(t *testing.T) {
	var got http.Header
	var query map[string][]string
	endpoint := ""
	apitest.Serve(t, &endpoint, func(w http.ResponseWriter, r *http.Request) {
		got, query = r.Header, r.URL.Query()
		apitest.JSON(map[string]any{
			"current": map[string]any{"temperature_2m": 21.5, "relative_humidity_2m": 40},
		})(w, r)
	})

	c, err := Current[conditions](t.Context(), endpoint, 45.5, -122.65)
	if err != nil {
		t.Fatal(err)
	}
	if c.Temp != 21.5 || c.Humidity != 40 {
		t.Errorf("Current = %+v, want {21.5 40}", c)
	}
	want := map[string]string{
		"latitude":  "45.5",
		"longitude": "-122.65",
		"current":   "temperature_2m,relative_humidity_2m",
	}
	for k, v := range want {
		if query[k] == nil || query[k][0] != v {
			t.Errorf("query %s = %v, want %q", k, query[k], v)
		}
	}
	if got.Get("User-Agent") == "" {
		t.Error("request has no User-Agent")
	}
}

func TestCurrentErrors(t *testing.T) {
	tests := map[string]http.HandlerFunc{
		"HTTP error": apitest.Status(http.StatusServiceUnavailable),
		"bad JSON": func(w http.ResponseWriter, _ *http.Request) {
			w.Write([]byte("not json {{{"))
		},
	}
	for name, h := range tests {
		t.Run(name, func(t *testing.T) {
			endpoint := ""
			apitest.Serve(t, &endpoint, h)
			if _, err := Current[conditions](t.Context(), endpoint, 1, 2); err == nil {
				t.Error("want an error")
			}
		})
	}
}

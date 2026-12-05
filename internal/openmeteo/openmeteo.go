// Package openmeteo reads current conditions from the Open-Meteo APIs.
package openmeteo

import (
	"context"
	"net/url"
	"reflect"
	"strconv"
	"strings"

	"github.com/nicoleyson/vestaboard-note/internal/httpjson"
)

// API endpoints. They are variables so tests can point them at a fake.
var (
	ForecastURL   = "https://api.open-meteo.com/v1/forecast"
	AirQualityURL = "https://air-quality-api.open-meteo.com/v1/air-quality"
)

// Current fetches current conditions at lat/lon from the API at endpoint.
// T is a struct whose JSON tags name the variables to request, for example
//
//	struct {
//		UVIndex float64 `json:"uv_index"`
//	}
func Current[T any](ctx context.Context, endpoint string, lat, lon float64) (T, error) {
	q := url.Values{
		"latitude":  {strconv.FormatFloat(lat, 'f', -1, 64)},
		"longitude": {strconv.FormatFloat(lon, 'f', -1, 64)},
		"current":   {variables[T]()},
	}
	var resp struct {
		Current T `json:"current"`
	}
	err := httpjson.Get(ctx, endpoint+"?"+q.Encode(), &resp)
	return resp.Current, err
}

// variables lists the JSON field names of struct T, comma separated.
func variables[T any]() string {
	t := reflect.TypeFor[T]()
	names := make([]string, t.NumField())
	for i := range names {
		names[i], _, _ = strings.Cut(t.Field(i).Tag.Get("json"), ",")
	}
	return strings.Join(names, ",")
}

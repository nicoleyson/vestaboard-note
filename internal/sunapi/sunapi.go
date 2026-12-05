// Package sunapi fetches sunrise and sunset times from sunrise-sunset.org.
package sunapi

import (
	"context"
	"fmt"
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/httpjson"
)

// APIURL is the sunrise-sunset.org endpoint; tests may override it.
var APIURL = "https://api.sunrise-sunset.org/json"

type apiResponse struct {
	Results struct {
		Sunrise string `json:"sunrise"`
		Sunset  string `json:"sunset"`
	} `json:"results"`
	Status string `json:"status"`
}

// FetchTimes returns sunrise and sunset at lat/lon on the local date of
// date.
func FetchTimes(ctx context.Context, lat, lon float64, date time.Time) (rise, set time.Time, err error) {
	dateStr := date.Local().Format("2006-01-02")
	url := fmt.Sprintf("%s?lat=%f&lng=%f&date=%s&formatted=0", APIURL, lat, lon, dateStr)

	var data apiResponse
	if err := httpjson.Get(ctx, url, &data); err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("sunrise API: %w", err)
	}
	if data.Status != "OK" {
		return time.Time{}, time.Time{}, fmt.Errorf("sunrise API status: %s", data.Status)
	}

	rise, err = time.Parse(time.RFC3339, data.Results.Sunrise)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("parse sunrise: %w", err)
	}
	set, err = time.Parse(time.RFC3339, data.Results.Sunset)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("parse sunset: %w", err)
	}
	return rise, set, nil
}

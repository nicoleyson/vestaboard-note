// Package weather renders current conditions from nearby METAR reports.
package weather

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/geo"
	"github.com/nicoleyson/vestaboard-note/internal/httpjson"
	"github.com/nicoleyson/vestaboard-note/internal/layout"
)

var (
	metarStationsURL = "https://aviationweather.gov/api/data/airport"
	metarURL         = "https://aviationweather.gov/api/data/metar"
)

const metarSearchDelta = 2.0

func nearestStation(ctx context.Context, lat, lon float64) (string, error) {
	delta := metarSearchDelta
	for attempts := 0; attempts < 3; attempts++ {
		url := fmt.Sprintf("%s?bbox=%.4f,%.4f,%.4f,%.4f&format=json",
			metarStationsURL, lat-delta, lon-delta, lat+delta, lon+delta)

		var stations []struct {
			IcaoID string  `json:"icaoId"`
			Lat    float64 `json:"lat"`
			Lon    float64 `json:"lon"`
		}
		if err := httpjson.Get(ctx, url, &stations); err != nil {
			return "", err
		}
		if len(stations) > 0 {
			best := stations[0]
			bestDist := dist(lat, lon, best.Lat, best.Lon)
			for _, s := range stations[1:] {
				if d := dist(lat, lon, s.Lat, s.Lon); d < bestDist {
					best, bestDist = s, d
				}
			}
			return best.IcaoID, nil
		}
		delta *= 2
	}
	return "", fmt.Errorf("no metar station found near %.4f,%.4f", lat, lon)
}

// dist is a squared equirectangular distance in degrees, good enough to
// rank nearby stations. Longitude is scaled by latitude so stations to the
// east and west are not favored away from the equator.
func dist(lat1, lon1, lat2, lon2 float64) float64 {
	dlat := lat1 - lat2
	dlon := (lon1 - lon2) * math.Cos(lat1*math.Pi/180)
	return dlat*dlat + dlon*dlon
}

// condition is a weather description and the tile color shown with it.
type condition struct {
	desc  string
	color int
}

// phenomena maps METAR present-weather codes to conditions, in priority
// order. A group matches when it starts with one of the codes once its
// intensity (+/-) and vicinity (VC) markers are removed.
var phenomena = []struct {
	codes []string
	cond  condition
}{
	{[]string{"TS"}, condition{"THUNDERSTORM", layout.Violet}},
	{[]string{"FZRA", "FZDZ"}, condition{"FREEZING RAIN", layout.White}},
	{[]string{"BLSN"}, condition{"BLIZZARD", layout.White}},
	{[]string{"RASN", "SNRA"}, condition{"RAIN AND SNOW", layout.White}},
	{[]string{"SN", "SHSN", "SG", "PL"}, condition{"SNOW", layout.White}},
	{[]string{"SHRA"}, condition{"SHOWERS", layout.Blue}},
	{[]string{"RA", "DZ"}, condition{"RAIN", layout.Blue}},
	{[]string{"FG", "BR", "HZ"}, condition{"FOG", layout.White}},
}

var cloudCover = map[string]condition{
	"OVC": {"OVERCAST", layout.White},
	"BKN": {"CLOUDY", layout.White},
	"SCT": {"PARTLY CLOUDY", layout.White},
	"FEW": {"MOSTLY CLEAR", layout.Yellow},
}

var clearSky = condition{"CLEAR", layout.Yellow}

// conditionFromMetar describes a METAR observation, preferring present
// weather (rain, snow, ...) over cloud cover.
func conditionFromMetar(cover, rawOb string) condition {
	body, _, _ := strings.Cut(strings.ToUpper(rawOb), " RMK")
	groups := strings.Fields(body)
	if len(groups) > 0 {
		groups = groups[1:] // station identifier
	}
	for i, g := range groups {
		g = strings.TrimLeft(g, "+-")
		groups[i] = strings.TrimPrefix(g, "VC")
	}
	for _, p := range phenomena {
		for _, g := range groups {
			if slices.ContainsFunc(p.codes, func(code string) bool { return strings.HasPrefix(g, code) }) {
				return p.cond
			}
		}
	}
	if c, ok := cloudCover[cover]; ok {
		return c
	}
	return clearSky
}

// Fetch returns current conditions at the weather station nearest
// lat/lon.
func Fetch(ctx context.Context, now time.Time, lat, lon float64) ([3]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	stationID, err := nearestStation(ctx, lat, lon)
	if err != nil {
		return [3]string{}, fmt.Errorf("metar station lookup: %w", err)
	}

	url := fmt.Sprintf("%s?ids=%s&format=json", metarURL, stationID)
	var results []struct {
		Temp  float64 `json:"temp"`
		Cover string  `json:"cover"`
		RawOb string  `json:"rawOb"`
	}
	if err := httpjson.Get(ctx, url, &results); err != nil {
		return [3]string{}, fmt.Errorf("metar fetch: %w", err)
	}
	if len(results) == 0 {
		return [3]string{}, fmt.Errorf("metar: no data for station %s", stationID)
	}

	obs := results[0]
	fahrenheit := geo.IsFahrenheitCountry(lat, lon)
	var temp float64
	var unit string
	if fahrenheit {
		temp = math.Round(geo.Fahrenheit(obs.Temp))
		unit = "F"
	} else {
		temp = math.Round(obs.Temp)
		unit = "C"
	}

	cond := conditionFromMetar(obs.Cover, obs.RawOb)
	return layout.Card(cond.color, fmt.Sprintf("%.0f%s %s", temp, unit, now.Format("1/2")), cond.desc), nil
}

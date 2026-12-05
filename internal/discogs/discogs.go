// Package discogs picks a record from a Discogs collection to match the weather and time of day.
package discogs

import (
	"context"
	"fmt"
	"math/rand"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/httpjson"
	"github.com/nicoleyson/vestaboard-note/internal/layout"
	"github.com/nicoleyson/vestaboard-note/internal/openmeteo"
	"github.com/nicoleyson/vestaboard-note/internal/season"
)

// apiBase is the Discogs API root. It is a variable so tests can fake it.
var apiBase = "https://api.discogs.com"

type collectionPage struct {
	Pagination struct {
		Pages int `json:"pages"`
	} `json:"pagination"`
	Releases []struct {
		BasicInformation struct {
			Title   string `json:"title"`
			Artists []struct {
				Name string `json:"name"`
			} `json:"artists"`
			Styles []string `json:"styles"`
			Genres []string `json:"genres"`
		} `json:"basic_information"`
	} `json:"releases"`
}

type record struct {
	artist string
	title  string
	styles []string
}

func fetchCollection(ctx context.Context, username, token string) ([]record, error) {
	auth := http.Header{"Authorization": {"Discogs token=" + token}}
	var records []record
	for page := 1; ; page++ {
		endpoint := fmt.Sprintf("%s/users/%s/collection/folders/0/releases?per_page=100&page=%d", apiBase, url.PathEscape(username), page)
		ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		var pg collectionPage
		err := httpjson.GetWithHeader(ctx, endpoint, auth, &pg)
		cancel()
		if err != nil {
			return nil, fmt.Errorf("discogs collection page %d: %w", page, err)
		}
		for _, rel := range pg.Releases {
			info := rel.BasicInformation
			artist := ""
			if len(info.Artists) > 0 {
				artist = cleanArtistName(info.Artists[0].Name)
			}
			records = append(records, record{
				artist: artist,
				title:  info.Title,
				styles: slices.Concat(info.Styles, info.Genres),
			})
		}
		if page >= pg.Pagination.Pages {
			return records, nil
		}
	}
}

func cleanArtistName(name string) string {
	if idx := strings.LastIndex(name, " ("); idx != -1 {
		return name[:idx]
	}
	return name
}

func matchesAny(styles, have []string) bool {
	return slices.ContainsFunc(styles, func(want string) bool {
		return slices.ContainsFunc(have, func(h string) bool { return strings.EqualFold(want, h) })
	})
}

func scoreRecord(r record, weatherStyles, timeStyles []string, slot timeSlot) int {
	score := 1
	if matchesAny(weatherStyles, r.styles) {
		score += 2
	}
	if matchesAny(timeStyles, r.styles) {
		score++
	}
	if titleMatchesSlot(r.title, slot) {
		score += 3
	}
	return score
}

func weightedPick(records []record, scores []int) record {
	total := 0
	for _, s := range scores {
		total += s
	}
	n := rand.Intn(total)
	for i, s := range scores {
		n -= s
		if n < 0 {
			return records[i]
		}
	}
	return records[len(records)-1]
}

// Fetch picks a record from username's collection that suits the current
// weather at lat/lon and the time of day.
func Fetch(ctx context.Context, now time.Time, username, token string, lat, lon float64) ([3]string, error) {
	// Without the weather the pick falls back to clear-sky styles.
	wmoCode, _ := fetchWMO(ctx, lat, lon)

	s, _ := season.Current(now, lat)
	slot := timeSlotFor(now)

	weatherStyles := stylesFor(wmoCode, s)
	timeStyles := timeSlotStyles[slot]
	label := vibeLabel(wmoCode, s, slot)

	records, err := fetchCollection(ctx, username, token)
	if err != nil {
		return [3]string{}, err
	}
	if len(records) == 0 {
		return [3]string{}, fmt.Errorf("discogs collection is empty")
	}

	scores := make([]int, len(records))
	for i, r := range records {
		scores[i] = scoreRecord(r, weatherStyles, timeStyles, slot)
	}

	chosen := weightedPick(records, scores)

	return [3]string{
		layout.Center(label, layout.Cols),
		layout.PadRight(layout.Truncate(layout.StripEmoji(chosen.artist), layout.Cols), layout.Cols),
		layout.PadRight(layout.Truncate(layout.StripEmoji(chosen.title), layout.Cols), layout.Cols),
	}, nil
}

func fetchWMO(ctx context.Context, lat, lon float64) (int, error) {
	c, err := openmeteo.Current[struct {
		WeatherCode int `json:"weather_code"`
	}](ctx, openmeteo.ForecastURL, lat, lon)
	if err != nil {
		return 0, fmt.Errorf("open-meteo weather code: %w", err)
	}
	return c.WeatherCode, nil
}

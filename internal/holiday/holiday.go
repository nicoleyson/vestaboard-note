// Package holiday finds public holidays and observances for a location and
// renders them as decorated board signs.
package holiday

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/httpjson"
	"github.com/nicoleyson/vestaboard-note/internal/layout"
)

// Endpoints are variables so tests can point them at a local server.
var (
	nominatimURL = "https://nominatim.openstreetmap.org/reverse"
	nagerURL     = "https://date.nager.at/api/v3/PublicHolidays"
)

type nominatimResponse struct {
	Address struct {
		CountryCode string `json:"country_code"`
	} `json:"address"`
}

type nagerHoliday struct {
	Date string `json:"date"`
	Name string `json:"localName"`
}

// Observance is a user-defined day to celebrate. Date is "MM-DD" for a
// yearly observance or "YYYY-MM-DD" for a single occurrence.
type Observance struct {
	Name string `yaml:"name"`
	Date string `yaml:"date"`
}

// Options customizes holiday lookup.
type Options struct {
	// Observances are extra days that count as holidays.
	Observances []Observance
	// Exclude drops holidays whose names contain any of these strings
	// (case-insensitive).
	Exclude []string
}

func countryCode(ctx context.Context, lat, lon float64) (string, error) {
	url := fmt.Sprintf("%s?lat=%f&lon=%f&format=json&zoom=3", nominatimURL, lat, lon)
	var resp nominatimResponse
	if err := httpjson.Get(ctx, url, &resp); err != nil {
		return "", fmt.Errorf("reverse geocode: %w", err)
	}
	code := strings.ToUpper(resp.Address.CountryCode)
	if code == "" {
		return "", fmt.Errorf("no country code returned for lat=%.4f lon=%.4f", lat, lon)
	}
	return code, nil
}

func fetchHolidays(ctx context.Context, code string, year int) ([]nagerHoliday, error) {
	url := fmt.Sprintf("%s/%d/%s", nagerURL, year, code)
	var holidays []nagerHoliday
	if err := httpjson.Get(ctx, url, &holidays); err != nil {
		return nil, fmt.Errorf("fetch holidays: %w", err)
	}
	return holidays, nil
}

func findToday(holidays []nagerHoliday, today string) string {
	for _, h := range holidays {
		if h.Date == today {
			return h.Name
		}
	}
	return ""
}

func observanceToday(now time.Time, country string) string {
	if now.Month() == time.October && now.Day() == 31 {
		return "Halloween"
	}
	if country != "US" {
		return ""
	}
	switch {
	case now.Month() == time.February && now.Day() == 2:
		return "Groundhog Day"
	case now.Month() == time.February && now.Day() == 14:
		return "Valentine's Day"
	case now.Month() == time.March && now.Day() == 17:
		return "St. Patrick's Day"
	case now.Month() == time.May && nthWeekdayOfMonth(now, time.Sunday) == 2:
		return "Mother's Day"
	case now.Month() == time.June && nthWeekdayOfMonth(now, time.Sunday) == 3:
		return "Father's Day"
	case now.Month() == time.November && nthWeekdayOfMonth(now, time.Thursday) == 4:
		return "Thanksgiving"
	}
	return ""
}

func customObservanceToday(now time.Time, observances []Observance) string {
	for _, observance := range observances {
		if strings.TrimSpace(observance.Name) == "" {
			continue
		}
		if observance.Date == now.Format("01-02") || observance.Date == now.Format(time.DateOnly) {
			return strings.TrimSpace(observance.Name)
		}
	}
	return ""
}

func isExcluded(name string, excluded []string) bool {
	name = strings.ToUpper(strings.TrimSpace(name))
	for _, value := range excluded {
		value = strings.ToUpper(strings.TrimSpace(value))
		if value != "" && strings.Contains(name, value) {
			return true
		}
	}
	return false
}

func filterExcluded(holidays []nagerHoliday, excluded []string) []nagerHoliday {
	filtered := make([]nagerHoliday, 0, len(holidays))
	for _, item := range holidays {
		if !isExcluded(item.Name, excluded) {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func nthWeekdayOfMonth(date time.Time, weekday time.Weekday) int {
	if date.Weekday() != weekday {
		return 0
	}
	return (date.Day()-1)/7 + 1
}

func findNext(holidays []nagerHoliday, after string) (name string, days int) {
	afterTime, err := time.Parse(time.DateOnly, after)
	if err != nil {
		return "", 0
	}
	for _, h := range holidays {
		if h.Date > after {
			d, err := time.Parse(time.DateOnly, h.Date)
			if err != nil {
				continue
			}
			return h.Name, int(math.Round(d.Sub(afterTime).Hours() / 24))
		}
	}
	return "", 0
}

// Theme is the color palette for holidays whose names contain one of its
// keywords as a whole word.
type Theme struct {
	Keywords []string
	// Palette is the tile colors, repeated across a row.
	Palette []int
}

// themes is ordered so that more specific keywords win, e.g. LUNAR NEW
// YEAR before NEW YEAR.
var themes = []Theme{
	{[]string{"CHRISTMAS"}, []int{layout.Red, layout.Green}},
	{[]string{"LUNAR NEW YEAR", "CHINESE NEW YEAR"}, []int{layout.Red, layout.Yellow}},
	{[]string{"NEW YEAR"}, []int{layout.Violet, layout.Yellow}},
	{[]string{"HALLOWEEN"}, []int{layout.Orange, layout.Black}},
	{[]string{"INDEPENDENCE", "NATIONAL DAY"}, []int{layout.Red, layout.White, layout.Blue}},
	{[]string{"THANKSGIVING"}, []int{layout.Orange, layout.Yellow}},
	{[]string{"EASTER"}, []int{layout.Red, layout.Green, layout.Yellow}},
	{[]string{"VALENTINE"}, []int{layout.Red, layout.Heart}},
	{[]string{"PATRICK"}, []int{layout.Green, layout.White}},
	{[]string{"DIWALI", "DEEPAVALI"}, []int{layout.Yellow, layout.Orange}},
	{[]string{"HANUKKAH", "CHANUKAH"}, []int{layout.Blue, layout.White}},
	{[]string{"EID"}, []int{layout.Green, layout.White}},
	{[]string{"LABOR", "WORKERS"}, []int{layout.Blue, layout.White}},
	{[]string{"MEMORIAL"}, []int{layout.Red, layout.White, layout.Blue}},
	{[]string{"VETERANS"}, []int{layout.Red, layout.White, layout.Blue}},
	{[]string{"MARTIN LUTHER"}, []int{layout.Blue, layout.White}},
	{[]string{"PRESIDENTS"}, []int{layout.Red, layout.White, layout.Blue}},
	{[]string{"GUY FAWKES"}, []int{layout.Orange, layout.Black}},
	{[]string{"BASTILLE"}, []int{layout.Blue, layout.White, layout.Red}},
	{[]string{"ANZAC"}, []int{layout.Red, layout.White}},
	{[]string{"REMEMBRANCE"}, []int{layout.Red, layout.White}},
	{[]string{"ARMISTICE"}, []int{layout.Red, layout.White}},
	{[]string{"MIDSUMMER", "MIDSOMMAR"}, []int{layout.Yellow, layout.Green, layout.White}},
	{[]string{"HOLI"}, []int{layout.Red, layout.Yellow, layout.Green, layout.Blue, layout.Violet, layout.Yellow}},
	{[]string{"NOWRUZ"}, []int{layout.Green, layout.White}},
	{[]string{"VESAK", "WESAK", "BUDDHA"}, []int{layout.Orange, layout.White}},
	{[]string{"CARNIVAL", "MARDI GRAS"}, []int{layout.Violet, layout.Yellow, layout.Green}},
	{[]string{"BONFIRE"}, []int{layout.Orange, layout.Red, layout.Black}},
	{[]string{"LIBERATION"}, []int{layout.Red, layout.White}},
	{[]string{"FREEDOM"}, []int{layout.Red, layout.White, layout.Blue}},
	{[]string{"CONSTITUTION"}, []int{layout.Blue, layout.White, layout.Red}},
	{[]string{"REPUBLIC"}, []int{layout.Orange, layout.White, layout.Green}},
	{[]string{"MOTHER"}, []int{layout.Red, layout.Heart, layout.White}},
	{[]string{"FATHER"}, []int{layout.Blue, layout.White}},
	{[]string{"CHILDREN"}, []int{layout.Red, layout.Yellow, layout.Green, layout.Blue, layout.Violet, layout.Yellow}},
	{[]string{"JUNETEENTH"}, []int{layout.Red, layout.Black, layout.Green}},
	{[]string{"KWANZAA"}, []int{layout.Red, layout.Black, layout.Green}},
	{[]string{"ONAM"}, []int{layout.Yellow, layout.Green, layout.White}},
	{[]string{"SONGKRAN"}, []int{layout.Blue, layout.White}},
	{[]string{"CHUSEOK"}, []int{layout.Orange, layout.Yellow}},
	{[]string{"OKTOBERFEST"}, []int{layout.Blue, layout.White}},
	{[]string{"RAMADAN"}, []int{layout.Green, layout.White, layout.Yellow}},
	{[]string{"DAY OF THE DEAD", "DIA DE"}, []int{layout.Orange, layout.Violet, layout.Yellow}},
	{[]string{"NOCHE BUENA", "NOCHEBUENA"}, []int{layout.Red, layout.Green}},
	{[]string{"AUSTRALIA"}, []int{layout.Green, layout.Yellow}},
	{[]string{"CANADA"}, []int{layout.Red, layout.White}},
}

// Themes returns all holiday themes in match order.
func Themes() []Theme { return slices.Clone(themes) }

// ThemeFor returns the theme for a holiday name, if one matches.
func ThemeFor(name string) (Theme, bool) {
	name = strings.ToUpper(name)
	for _, t := range themes {
		if slices.ContainsFunc(t.Keywords, func(k string) bool { return containsWord(name, k) }) {
			return t, true
		}
	}
	return Theme{}, false
}

// containsWord reports whether s contains word as whole words, allowing a
// plural or possessive S: "HOLI" matches "HOLI" but not "BANK HOLIDAY", and
// "MOTHER" matches "MOTHERS DAY".
func containsWord(s, word string) bool {
	isLetter := func(i int) bool { return i >= 0 && i < len(s) && s[i] >= 'A' && s[i] <= 'Z' }
	for i := 0; ; {
		j := strings.Index(s[i:], word)
		if j < 0 {
			return false
		}
		start, end := i+j, i+j+len(word)
		if end < len(s) && s[end] == 'S' {
			end++
		}
		if !isLetter(start-1) && !isLetter(end) {
			return true
		}
		i = start + 1
	}
}

// artStrip is the decorative row for a holiday sign.
func artStrip(name string) string {
	if t, ok := ThemeFor(name); ok {
		return layout.Strip(t.Palette...)
	}
	return layout.ColorRow(layout.Yellow)
}

func wrapRows(name string) (row2, row3 string) {
	lines := layout.Wrap(strings.ToUpper(name), layout.Cols)
	if len(lines) > 0 {
		row2 = layout.Center(strings.TrimSpace(lines[0]), layout.Cols)
	}
	if len(lines) > 1 {
		row3 = layout.Center(strings.TrimSpace(lines[1]), layout.Cols)
	}
	return
}

func holidaySign(name string) [3]string {
	decoration := artStrip(name)
	row2, row3 := wrapRows(name)
	if row3 == "" {
		row3 = decoration
	}
	return [3]string{decoration, row2, row3}
}

// Today returns the name of today's holiday at lat/lon, including built-in
// and custom observances and honoring exclusions, or "" if there is none.
func Today(ctx context.Context, lat, lon float64, opts Options) (string, error) {
	l, err := lookupAt(ctx, time.Now(), lat, lon, opts)
	return l.today, err
}

// Fetch returns a holiday sign for today, or a countdown to the next
// holiday. The bool is true (trivial) when today is not a holiday.
func Fetch(ctx context.Context, lat, lon float64, opts Options) ([3]string, bool, error) {
	return fetchAt(ctx, time.Now(), lat, lon, opts)
}

// lookup is today's holiday, if any, and what is needed to find the next.
type lookup struct {
	today    string
	country  string
	holidays []nagerHoliday // this year's public holidays, minus exclusions
}

// lookupAt resolves today's holiday: custom observances first, then
// built-in observances, then public holidays for the country at lat/lon.
func lookupAt(ctx context.Context, now time.Time, lat, lon float64, opts Options) (lookup, error) {
	allowed := func(name string) bool { return name != "" && !isExcluded(name, opts.Exclude) }
	if name := customObservanceToday(now, opts.Observances); allowed(name) {
		return lookup{today: name}, nil
	}
	if name := observanceToday(now, ""); allowed(name) { // global, no network needed
		return lookup{today: name}, nil
	}
	code, err := countryCode(ctx, lat, lon)
	if err != nil {
		return lookup{}, err
	}
	if name := observanceToday(now, code); allowed(name) {
		return lookup{today: name, country: code}, nil
	}
	holidays, err := fetchHolidays(ctx, code, now.Year())
	if err != nil {
		return lookup{}, err
	}
	holidays = filterExcluded(holidays, opts.Exclude)
	return lookup{today: findToday(holidays, now.Format(time.DateOnly)), country: code, holidays: holidays}, nil
}

func fetchAt(ctx context.Context, now time.Time, lat, lon float64, opts Options) ([3]string, bool, error) {
	l, err := lookupAt(ctx, now, lat, lon, opts)
	if err != nil {
		return [3]string{}, false, err
	}
	if l.today != "" {
		return holidaySign(l.today), false, nil
	}

	today := now.Format(time.DateOnly)
	next, days := findNext(l.holidays, today)
	if next == "" {
		if nextYear, err := fetchHolidays(ctx, l.country, now.Year()+1); err == nil {
			next, days = findNext(filterExcluded(nextYear, opts.Exclude), today)
		}
	}
	if next == "" {
		return layout.Card(layout.Black, "NO HOLIDAYS", "FOUND"), true, nil
	}
	row2, _ := wrapRows(next)
	return [3]string{artStrip(next), row2, layout.Center(layout.RelativeDays(days), layout.Cols)}, true, nil
}

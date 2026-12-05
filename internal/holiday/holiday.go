// Package holiday finds public holidays and observances for a location and
// renders them as decorated board signs.
package holiday

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/layout"
)

// Endpoints are variables so tests can point them at a local server.
var (
	nominatimURL = "https://nominatim.openstreetmap.org/reverse"
	nagerURL     = "https://date.nager.at/api/v3/PublicHolidays"
)

const userAgent = "vestaboard-note/1.0 (https://github.com/nicoleyson/vestaboard-note)"

var httpClient = &http.Client{Timeout: 10 * time.Second}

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

func getJSON(url string, target any) error {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d from %s", resp.StatusCode, url)
	}
	return json.NewDecoder(resp.Body).Decode(target)
}

func countryCode(lat, lon float64) (string, error) {
	url := fmt.Sprintf("%s?lat=%f&lon=%f&format=json&zoom=3", nominatimURL, lat, lon)
	var resp nominatimResponse
	if err := getJSON(url, &resp); err != nil {
		return "", fmt.Errorf("reverse geocode: %w", err)
	}
	code := strings.ToUpper(resp.Address.CountryCode)
	if code == "" {
		return "", fmt.Errorf("no country code returned for lat=%.4f lon=%.4f", lat, lon)
	}
	return code, nil
}

func fetchHolidays(code string, year int) ([]nagerHoliday, error) {
	url := fmt.Sprintf("%s/%d/%s", nagerURL, year, code)
	var holidays []nagerHoliday
	if err := getJSON(url, &holidays); err != nil {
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

func artStrip(name string) string {
	n := strings.ToUpper(name)

	type rule struct {
		keyword string
		strip   string
	}

	rules := []rule{
		// Christmas: red/green alternating
		{"CHRISTMAS", "{63}{66}{63}{66}{63}{66}{63}{66}{63}{66}{63}{66}{63}{66}{63}"},
		// Lunar New Year / Chinese New Year: red/gold(yellow) — must precede NEW YEAR
		{"LUNAR NEW YEAR", "{63}{65}{63}{65}{63}{65}{63}{65}{63}{65}{63}{65}{63}{65}{63}"},
		{"CHINESE NEW YEAR", "{63}{65}{63}{65}{63}{65}{63}{65}{63}{65}{63}{65}{63}{65}{63}"},
		// New Year: violet/yellow sparkle
		{"NEW YEAR", "{68}{65}{68}{65}{68}{65}{68}{65}{68}{65}{68}{65}{68}{65}{68}"},
		// Halloween: orange/black
		{"HALLOWEEN", "{64}{70}{64}{70}{64}{70}{64}{70}{64}{70}{64}{70}{64}{70}{64}"},
		// Independence / 4th of July / National Day (generic): red/white/blue
		{"INDEPENDENCE", "{63}{69}{67}{63}{69}{67}{63}{69}{67}{63}{69}{67}{63}{69}{67}"},
		{"NATIONAL DAY", "{63}{69}{67}{63}{69}{67}{63}{69}{67}{63}{69}{67}{63}{69}{67}"},
		// Thanksgiving: orange/yellow harvest
		{"THANKSGIVING", "{64}{65}{64}{65}{64}{65}{64}{65}{64}{65}{64}{65}{64}{65}{64}"},
		// Easter: red/green/yellow (bright pastels)
		{"EASTER", "{63}{66}{65}{63}{66}{65}{63}{66}{65}{63}{66}{65}{63}{66}{65}"},
		// Valentine's Day: red with hearts
		{"VALENTINE", "{63}{62}{63}{62}{63}{62}{63}{62}{63}{62}{63}{62}{63}{62}{63}"},
		// St. Patrick's Day: green/white
		{"PATRICK", "{66}{69}{66}{69}{66}{69}{66}{69}{66}{69}{66}{69}{66}{69}{66}"},
		// Diwali / Deepavali: yellow/orange festival of lights
		{"DIWALI", "{65}{64}{65}{64}{65}{64}{65}{64}{65}{64}{65}{64}{65}{64}{65}"},
		{"DEEPAVALI", "{65}{64}{65}{64}{65}{64}{65}{64}{65}{64}{65}{64}{65}{64}{65}"},
		// Hanukkah: blue/white
		{"HANUKKAH", "{67}{69}{67}{69}{67}{69}{67}{69}{67}{69}{67}{69}{67}{69}{67}"},
		{"CHANUKAH", "{67}{69}{67}{69}{67}{69}{67}{69}{67}{69}{67}{69}{67}{69}{67}"},
		// Eid: green/white crescent palette
		{"EID", "{66}{69}{66}{69}{66}{69}{66}{69}{66}{69}{66}{69}{66}{69}{66}"},
		// Labor / Workers: blue/white
		{"LABOR", "{67}{69}{67}{69}{67}{69}{67}{69}{67}{69}{67}{69}{67}{69}{67}"},
		{"WORKERS", "{67}{69}{67}{69}{67}{69}{67}{69}{67}{69}{67}{69}{67}{69}{67}"},
		// Memorial: red/white/blue
		{"MEMORIAL", "{63}{69}{67}{63}{69}{67}{63}{69}{67}{63}{69}{67}{63}{69}{67}"},
		// Veterans: red/white/blue
		{"VETERANS", "{63}{69}{67}{63}{69}{67}{63}{69}{67}{63}{69}{67}{63}{69}{67}"},
		// Martin Luther King: blue/white
		{"MARTIN LUTHER", "{67}{69}{67}{69}{67}{69}{67}{69}{67}{69}{67}{69}{67}{69}{67}"},
		// Presidents / Washington / Lincoln: red/white/blue
		{"PRESIDENTS", "{63}{69}{67}{63}{69}{67}{63}{69}{67}{63}{69}{67}{63}{69}{67}"},
		// Guy Fawkes: orange/black bonfire
		{"GUY FAWKES", "{64}{70}{64}{70}{64}{70}{64}{70}{64}{70}{64}{70}{64}{70}{64}"},
		// Bastille: blue/white/red (France)
		{"BASTILLE", "{67}{69}{63}{67}{69}{63}{67}{69}{63}{67}{69}{63}{67}{69}{63}"},
		// Anzac / Remembrance / Armistice: red/white (poppy)
		{"ANZAC", "{63}{69}{63}{69}{63}{69}{63}{69}{63}{69}{63}{69}{63}{69}{63}"},
		{"REMEMBRANCE", "{63}{69}{63}{69}{63}{69}{63}{69}{63}{69}{63}{69}{63}{69}{63}"},
		{"ARMISTICE", "{63}{69}{63}{69}{63}{69}{63}{69}{63}{69}{63}{69}{63}{69}{63}"},
		// Midsummer / Midsommar (Scandinavia): yellow/green/white
		{"MIDSUMMER", "{65}{66}{69}{65}{66}{69}{65}{66}{69}{65}{66}{69}{65}{66}{69}"},
		{"MIDSOMMAR", "{65}{66}{69}{65}{66}{69}{65}{66}{69}{65}{66}{69}{65}{66}{69}"},
		// Holi (India): festival of colors — rainbow
		{"HOLI", "{63}{65}{66}{67}{68}{65}{63}{65}{66}{67}{68}{65}{63}{65}{66}"},
		// Nowruz (Persian New Year): green/white (spring)
		{"NOWRUZ", "{66}{69}{66}{69}{66}{69}{66}{69}{66}{69}{66}{69}{66}{69}{66}"},
		// Wesak / Vesak / Buddha Purnima: saffron/white
		{"VESAK", "{64}{69}{64}{69}{64}{69}{64}{69}{64}{69}{64}{69}{64}{69}{64}"},
		{"WESAK", "{64}{69}{64}{69}{64}{69}{64}{69}{64}{69}{64}{69}{64}{69}{64}"},
		{"BUDDHA", "{64}{69}{64}{69}{64}{69}{64}{69}{64}{69}{64}{69}{64}{69}{64}"},
		// Carnival / Mardi Gras: purple/gold/green
		{"CARNIVAL", "{68}{65}{66}{68}{65}{66}{68}{65}{66}{68}{65}{66}{68}{65}{66}"},
		{"MARDI GRAS", "{68}{65}{66}{68}{65}{66}{68}{65}{66}{68}{65}{66}{68}{65}{66}"},
		// Bonfire Night (UK): orange/red/black
		{"BONFIRE", "{64}{63}{70}{64}{63}{70}{64}{63}{70}{64}{63}{70}{64}{63}{70}"},
		// Liberation Day / Freedom Day (various): red/white
		{"LIBERATION", "{63}{69}{63}{69}{63}{69}{63}{69}{63}{69}{63}{69}{63}{69}{63}"},
		{"FREEDOM", "{63}{69}{67}{63}{69}{67}{63}{69}{67}{63}{69}{67}{63}{69}{67}"},
		// Constitution Day (various): blue/white/red
		{"CONSTITUTION", "{67}{69}{63}{67}{69}{63}{67}{69}{63}{67}{69}{63}{67}{69}{63}"},
		// Republic Day (India / others): saffron/white/green
		{"REPUBLIC", "{64}{69}{66}{64}{69}{66}{64}{69}{66}{64}{69}{66}{64}{69}{66}"},
		// Mother's Day / Father's Day: pink/white hearts
		{"MOTHER", "{63}{62}{69}{63}{62}{69}{63}{62}{69}{63}{62}{69}{63}{62}{69}"},
		{"FATHER", "{67}{69}{67}{69}{67}{69}{67}{69}{67}{69}{67}{69}{67}{69}{67}"},
		// Children's Day: rainbow
		{"CHILDREN", "{63}{65}{66}{67}{68}{65}{63}{65}{66}{67}{68}{65}{63}{65}{66}"},
		// Juneteenth: red/black/green (Pan-African)
		{"JUNETEENTH", "{63}{70}{66}{63}{70}{66}{63}{70}{66}{63}{70}{66}{63}{70}{66}"},
		// Kwanzaa: red/black/green
		{"KWANZAA", "{63}{70}{66}{63}{70}{66}{63}{70}{66}{63}{70}{66}{63}{70}{66}"},
		// Onam (Kerala harvest festival): yellow/green/white
		{"ONAM", "{65}{66}{69}{65}{66}{69}{65}{66}{69}{65}{66}{69}{65}{66}{69}"},
		// Songkran (Thai New Year / water festival): blue/white
		{"SONGKRAN", "{67}{69}{67}{69}{67}{69}{67}{69}{67}{69}{67}{69}{67}{69}{67}"},
		// Chuseok /추석 (Korean harvest): orange/yellow
		{"CHUSEOK", "{64}{65}{64}{65}{64}{65}{64}{65}{64}{65}{64}{65}{64}{65}{64}"},
		// Oktoberfest: blue/white (Bavaria)
		{"OKTOBERFEST", "{67}{69}{67}{69}{67}{69}{67}{69}{67}{69}{67}{69}{67}{69}{67}"},
		// Ramadan: green/white/gold crescent
		{"RAMADAN", "{66}{69}{65}{66}{69}{65}{66}{69}{65}{66}{69}{65}{66}{69}{65}"},
		// Day of the Dead / Dia de Muertos: orange/violet/yellow
		{"DAY OF THE DEAD", "{64}{68}{65}{64}{68}{65}{64}{68}{65}{64}{68}{65}{64}{68}{65}"},
		{"DIA DE", "{64}{68}{65}{64}{68}{65}{64}{68}{65}{64}{68}{65}{64}{68}{65}"},
		// Noche Buena / Christmas Eve (Latin America): red/green
		{"NOCHE BUENA", "{63}{66}{63}{66}{63}{66}{63}{66}{63}{66}{63}{66}{63}{66}{63}"},
		{"NOCHEBUENA", "{63}{66}{63}{66}{63}{66}{63}{66}{63}{66}{63}{66}{63}{66}{63}"},
		// Australia Day: green/gold
		{"AUSTRALIA", "{66}{65}{66}{65}{66}{65}{66}{65}{66}{65}{66}{65}{66}{65}{66}"},
		// Canada Day: red/white
		{"CANADA", "{63}{69}{63}{69}{63}{69}{63}{69}{63}{69}{63}{69}{63}{69}{63}"},
	}

	for _, r := range rules {
		if strings.Contains(n, r.keyword) {
			return r.strip
		}
	}

	return layout.ColorRow(65)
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

// TodaysName returns today's public holiday name in upper case, or "" if
// there is none or the lookup fails.
func TodaysName(lat, lon float64) string {
	return todaysName(time.Now(), lat, lon)
}

func todaysName(now time.Time, lat, lon float64) string {
	code, err := countryCode(lat, lon)
	if err != nil {
		return ""
	}
	holidays, err := fetchHolidays(code, now.Year())
	if err != nil {
		return ""
	}
	return strings.ToUpper(findToday(holidays, now.Format(time.DateOnly)))
}

// FetchWithOptions returns a holiday sign for today, or a countdown to the
// next holiday. The bool is true (trivial) when today is not a holiday.
func FetchWithOptions(lat, lon float64, options Options) ([3]string, bool, error) {
	return fetchAt(time.Now(), lat, lon, options)
}

func fetchAt(now time.Time, lat, lon float64, options Options) ([3]string, bool, error) {
	today := now.Format(time.DateOnly)
	if name := customObservanceToday(now, options.Observances); name != "" && !isExcluded(name, options.Exclude) {
		return holidaySign(name), false, nil
	}
	if name := observanceToday(now, ""); name != "" && !isExcluded(name, options.Exclude) {
		return holidaySign(name), false, nil
	}

	code, err := countryCode(lat, lon)
	if err != nil {
		return [3]string{}, false, err
	}
	if name := observanceToday(now, code); name != "" && !isExcluded(name, options.Exclude) {
		return holidaySign(name), false, nil
	}

	holidays, err := fetchHolidays(code, now.Year())
	if err != nil {
		return [3]string{}, false, err
	}
	holidays = filterExcluded(holidays, options.Exclude)

	if name := findToday(holidays, today); name != "" {
		return holidaySign(name), false, nil
	}

	nextName, days := findNext(holidays, today)
	if nextName == "" {
		nextYear, err := fetchHolidays(code, now.Year()+1)
		if err == nil {
			nextYear = filterExcluded(nextYear, options.Exclude)
			nextName, days = findNext(nextYear, today)
		}
	}

	if nextName == "" {
		return [3]string{
			layout.ColorRow(70),
			layout.Center("NO HOLIDAYS", layout.Cols),
			layout.Center("FOUND", layout.Cols),
		}, true, nil
	}

	row2, _ := wrapRows(nextName)

	var row3 string
	switch days {
	case 0:
		row3 = layout.Center("TODAY", layout.Cols)
	case 1:
		row3 = layout.Center("TOMORROW", layout.Cols)
	default:
		row3 = layout.Center(fmt.Sprintf("IN %d DAYS", days), layout.Cols)
	}

	return [3]string{artStrip(nextName), row2, row3}, true, nil
}

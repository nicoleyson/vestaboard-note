package holiday

import (
	"strings"
	"testing"
	"time"
)

var testHolidays = []nagerHoliday{
	{Date: "2026-01-01", Name: "New Year's Day"},
	{Date: "2026-07-04", Name: "Independence Day"},
	{Date: "2026-10-31", Name: "Halloween"},
	{Date: "2026-12-25", Name: "Christmas Day"},
}

func TestFindToday_match(t *testing.T) {
	got := findToday(testHolidays, "2026-07-04")
	if got != "Independence Day" {
		t.Errorf("got %q, want %q", got, "Independence Day")
	}
}

func TestFindToday_noMatch(t *testing.T) {
	got := findToday(testHolidays, "2026-06-15")
	if got != "" {
		t.Errorf("got %q, want empty", got)
	}
}

func TestFindToday_empty(t *testing.T) {
	got := findToday(nil, "2026-01-01")
	if got != "" {
		t.Errorf("got %q, want empty", got)
	}
}

func TestObservanceToday_halloween(t *testing.T) {
	got := observanceToday(time.Date(2026, time.October, 31, 12, 0, 0, 0, time.UTC), "CA")
	if got != "Halloween" {
		t.Fatalf("got %q, want %q", got, "Halloween")
	}
}

func TestObservanceToday_regularDay(t *testing.T) {
	got := observanceToday(time.Date(2026, time.October, 30, 12, 0, 0, 0, time.UTC), "US")
	if got != "" {
		t.Fatalf("got %q, want empty", got)
	}
}

func TestObservanceToday_USDates(t *testing.T) {
	cases := []struct {
		date time.Time
		want string
	}{
		{time.Date(2026, time.February, 2, 12, 0, 0, 0, time.UTC), "Groundhog Day"},
		{time.Date(2026, time.February, 14, 12, 0, 0, 0, time.UTC), "Valentine's Day"},
		{time.Date(2026, time.March, 17, 12, 0, 0, 0, time.UTC), "St. Patrick's Day"},
		{time.Date(2026, time.May, 10, 12, 0, 0, 0, time.UTC), "Mother's Day"},
		{time.Date(2026, time.June, 21, 12, 0, 0, 0, time.UTC), "Father's Day"},
		{time.Date(2026, time.November, 26, 12, 0, 0, 0, time.UTC), "Thanksgiving"},
	}
	for _, tc := range cases {
		if got := observanceToday(tc.date, "US"); got != tc.want {
			t.Errorf("observanceToday(%s, US) = %q, want %q", tc.date.Format("2006-01-02"), got, tc.want)
		}
	}
}

func TestObservanceToday_USOnly(t *testing.T) {
	date := time.Date(2026, time.February, 14, 12, 0, 0, 0, time.UTC)
	if got := observanceToday(date, "CA"); got != "" {
		t.Fatalf("non-US Valentine's observance got %q, want empty", got)
	}
}

func TestCustomObservanceToday_recurringDate(t *testing.T) {
	now := time.Date(2026, time.June, 14, 12, 0, 0, 0, time.UTC)
	got := customObservanceToday(now, []Observance{{Name: "Family Day", Date: "06-14"}})
	if got != "Family Day" {
		t.Fatalf("got %q, want %q", got, "Family Day")
	}
}

func TestCustomObservanceToday_specificYear(t *testing.T) {
	observance := []Observance{{Name: "Reunion", Date: "2027-08-21"}}
	for _, tc := range []struct {
		date time.Time
		want string
	}{
		{time.Date(2027, time.August, 21, 12, 0, 0, 0, time.UTC), "Reunion"},
		{time.Date(2026, time.August, 21, 12, 0, 0, 0, time.UTC), ""},
	} {
		if got := customObservanceToday(tc.date, observance); got != tc.want {
			t.Errorf("customObservanceToday(%s) = %q, want %q", tc.date.Format("2006-01-02"), got, tc.want)
		}
	}
}

func TestIsExcluded_caseInsensitiveSubstring(t *testing.T) {
	if !isExcluded("Thanksgiving Day", []string{"thanksGivING"}) {
		t.Fatal("expected case-insensitive substring exclusion")
	}
	if isExcluded("Halloween", []string{"Christmas"}) {
		t.Fatal("unexpected exclusion")
	}
}

func TestFilterExcluded(t *testing.T) {
	got := filterExcluded([]nagerHoliday{{Name: "Thanksgiving Day"}, {Name: "Veterans Day"}}, []string{"thanksgiving"})
	if len(got) != 1 || got[0].Name != "Veterans Day" {
		t.Fatalf("filtered holidays = %#v, want only Veterans Day", got)
	}
}

func TestFindNext_basic(t *testing.T) {
	name, days := findNext(testHolidays, "2026-06-01")
	if name != "Independence Day" {
		t.Errorf("name: got %q, want %q", name, "Independence Day")
	}
	if days != 33 {
		t.Errorf("days: got %d, want 33", days)
	}
}

func TestFindNext_tomorrow(t *testing.T) {
	_, days := findNext(testHolidays, "2026-01-01")
	if days != 184 {
		t.Errorf("days from Jan 1 to Jul 4 2026: got %d, want 184", days)
	}
}

func TestFindNext_oneDayAway(t *testing.T) {
	_, days := findNext(testHolidays, "2026-07-03")
	if days != 1 {
		t.Errorf("got %d, want 1", days)
	}
}

func TestFindNext_noRemaining(t *testing.T) {
	name, days := findNext(testHolidays, "2026-12-31")
	if name != "" || days != 0 {
		t.Errorf("got (%q, %d), want (\"\", 0)", name, days)
	}
}

func TestFindNext_afterLastHolidayReturnsEmpty(t *testing.T) {
	name, days := findNext(testHolidays, "2026-12-26")
	if name != "" || days != 0 {
		t.Errorf("expected empty after last holiday of year, got (%q, %d)", name, days)
	}
}

func TestArtStrip_knownHolidays(t *testing.T) {
	cases := []struct {
		input   string
		contain string
	}{
		{"Christmas Day", "{63}{66}"},
		{"New Year's Day", "{68}{65}"},
		{"Halloween", "{64}{70}"},
		{"Independence Day", "{63}{69}{67}"},
		{"Thanksgiving Day", "{64}{65}"},
		{"Easter Sunday", "{63}{66}{65}"},
		{"Valentine's Day", "{63}{62}"},
		{"St. Patrick's Day", "{66}{69}"},
		{"Diwali", "{65}{64}"},
		{"Hanukkah", "{67}{69}"},
		{"Lunar New Year", "{63}{65}"},
		{"Eid al-Fitr", "{66}{69}"},
		{"Labor Day", "{67}{69}"},
		{"Memorial Day", "{63}{69}{67}"},
		{"Veterans Day", "{63}{69}{67}"},
		{"Martin Luther King Jr. Day", "{67}{69}"},
		{"Presidents' Day", "{63}{69}{67}"},
		{"Guy Fawkes Night", "{64}{70}"},
		{"Bastille Day", "{67}{69}{63}"},
		{"Anzac Day", "{63}{69}"},
		{"Remembrance Day", "{63}{69}"},
		{"Armistice Day", "{63}{69}"},
	}
	for _, c := range cases {
		got := artStrip(c.input)
		if !strings.Contains(got, c.contain) {
			t.Errorf("artStrip(%q): got %q, want it to contain %q", c.input, got, c.contain)
		}
	}
}

func TestArtStrip_unknownFallback(t *testing.T) {
	got := artStrip("Some Obscure Day")
	if !strings.Contains(got, "{65}") {
		t.Errorf("fallback should be yellow ({65}), got %q", got)
	}
}

func TestArtStrip_caseInsensitive(t *testing.T) {
	lower := artStrip("christmas day")
	upper := artStrip("CHRISTMAS DAY")
	if lower != upper {
		t.Errorf("artStrip should be case-insensitive: %q != %q", lower, upper)
	}
}

func TestHolidaySign_singleLineUsesDecorationOnTopAndBottom(t *testing.T) {
	got := holidaySign("Halloween")
	if got[0] != got[2] {
		t.Fatalf("top and bottom decorations differ: %q != %q", got[0], got[2])
	}
	if got[1] != "   HALLOWEEN   " {
		t.Fatalf("middle row = %q, want centered holiday name", got[1])
	}
}

func TestHolidaySign_multilineKeepsNameOnBottom(t *testing.T) {
	got := holidaySign("Independence Day")
	if got[2] == got[0] || got[2] == "" {
		t.Fatalf("multiline holiday should keep its second text row, got %q", got[2])
	}
}

func tileCount(strip string) int {
	count := 0
	i := 0
	for i < len(strip) {
		if strip[i] == '{' {
			j := strings.Index(strip[i:], "}")
			if j >= 0 {
				i += j + 1
				count++
				continue
			}
		}
		count++
		i++
	}
	return count
}

func TestArtStrip_allExactly15Tiles(t *testing.T) {
	names := []string{
		"Christmas Day", "New Year's Day", "Halloween", "Independence Day",
		"Thanksgiving Day", "Easter Sunday", "Valentine's Day", "St. Patrick's Day",
		"Diwali", "Deepavali", "Hanukkah", "Chanukah", "Lunar New Year",
		"Chinese New Year", "Eid al-Fitr", "Labor Day", "Workers' Day",
		"Memorial Day", "Veterans Day", "Martin Luther King Jr. Day",
		"Presidents' Day", "Guy Fawkes Night", "Bastille Day",
		"Anzac Day", "Remembrance Day", "Armistice Day",
		"Midsummer Day", "Midsommar", "Holi", "Nowruz",
		"Vesak", "Wesak", "Buddha Purnima",
		"Carnival", "Mardi Gras",
		"Bonfire Night",
		"Liberation Day", "Freedom Day",
		"Constitution Day",
		"Republic Day",
		"Mother's Day", "Father's Day", "Children's Day",
		"Juneteenth",
		"Kwanzaa",
		"Onam",
		"Songkran",
		"Chuseok",
		"Oktoberfest",
		"Ramadan",
		"Day of the Dead", "Dia de Muertos",
		"Noche Buena",
		"Australia Day",
		"Canada Day",
		"Some Unknown Holiday",
	}
	for _, name := range names {
		strip := artStrip(name)
		n := tileCount(strip)
		if n != 15 {
			t.Errorf("artStrip(%q) has %d tiles, want 15 (strip: %q)", name, n, strip)
		}
	}
}

func TestThemeForMatchesWholeWords(t *testing.T) {
	tests := []struct {
		name    string
		keyword string // first keyword of the expected theme, "" for none
	}{
		{"Holi", "HOLI"},
		{"Spring Bank Holiday", ""},
		{"Mother's Day", "MOTHER"},
		{"MOTHERS DAY", "MOTHER"},
		{"Chinese New Year", "LUNAR NEW YEAR"},
		{"New Year's Day", "NEW YEAR"},
		{"Eid al-Fitr", "EID"},
		{"Leiden Relief", ""},
	}
	for _, tt := range tests {
		th, ok := ThemeFor(tt.name)
		got := ""
		if ok {
			got = th.Keywords[0]
		}
		if got != tt.keyword {
			t.Errorf("ThemeFor(%q) = %q, want %q", tt.name, got, tt.keyword)
		}
	}
}

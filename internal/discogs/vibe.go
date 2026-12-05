package discogs

import (
	"strings"
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/season"
)

type timeSlot int

const (
	earlyMorning timeSlot = iota
	morning
	afternoon
	evening
	night
	lateNight
)

func timeSlotFor(t time.Time) timeSlot {
	h := t.Hour()
	switch {
	case h >= 5 && h < 9:
		return earlyMorning
	case h >= 9 && h < 12:
		return morning
	case h >= 12 && h < 17:
		return afternoon
	case h >= 17 && h < 20:
		return evening
	case h >= 20:
		return night
	default:
		return lateNight
	}
}

var timeSlotStyles = map[timeSlot][]string{
	earlyMorning: {"Ambient", "Acoustic", "Folk", "Lo-Fi", "Contemporary Jazz", "Piano", "Bossa Nova", "New Age"},
	morning:      {"Pop", "Soul", "Indie Pop", "Funk", "R&B", "Folk", "Soft Rock"},
	afternoon:    {"Rock", "Funk", "Soul", "Latin", "Indie Rock", "Alternative Rock", "Pop"},
	evening:      {"Singer/Songwriter", "Jazz", "R&B", "Soul", "Indie Folk", "Bossa Nova", "Contemporary Jazz"},
	night:        {"Electronic", "Post Bop", "Slowcore", "Dream Pop", "Ambient", "Neo-Soul", "Dark Jazz"},
	lateNight:    {"Ambient", "Drone", "Post Bop", "Electronic", "Dark Jazz", "Contemporary Jazz", "Lo-Fi"},
}

var timeSlotKeywords = map[timeSlot][]string{
	earlyMorning: {"5AM", "6AM", "7AM", "8AM", "MORNING", "DAWN", "SUNRISE", "EARLY", "RISE"},
	morning:      {"MORNING", "COFFEE", "BREAKFAST", "WAKE"},
	afternoon:    {"AFTERNOON", "MIDDAY", "LUNCH", "SUNDAY", "LAZY"},
	evening:      {"EVENING", "SUNSET", "DUSK", "GOLDEN HOUR", "TWILIGHT"},
	night:        {"NIGHT", "MIDNIGHT", "AFTER DARK", "LATE NIGHT", "LIGHTS OUT"},
	lateNight:    {"MIDNIGHT", "4AM", "3AM", "2AM", "1AM", "LATE NIGHT", "INSOMNIA", "SLEEPLESS", "INSOMNIAC", "AFTER HOURS"},
}

var timeSlotNames = map[timeSlot]string{
	earlyMorning: "DAYBREAK",
	morning:      "MORNING",
	afternoon:    "MIDDAY",
	evening:      "EVENING",
	night:        "NIGHT",
	lateNight:    "LATE NIGHT",
}

func titleMatchesSlot(title string, slot timeSlot) bool {
	upper := strings.ToUpper(title)
	for _, kw := range timeSlotKeywords[slot] {
		if strings.Contains(upper, kw) {
			return true
		}
	}
	return false
}

// conditionWords describe the sky in a label; clear skies use the season.
var conditionWords = map[string]string{
	"cloudy": "CLOUDY",
	"rain":   "RAINY",
	"snow":   "SNOWY",
	"fog":    "FOGGY",
}

// vibeLabel names the pick, such as "RAINY EVENING" or "WINTER MORNING".
// Storms override everything and nights ignore the weather.
func vibeLabel(wmoCode int, s season.Season, slot timeSlot) string {
	cond := conditionBucket(wmoCode)
	slotName := timeSlotNames[slot]
	switch {
	case cond == "storm":
		return "STORM PICK"
	case slot == night || slot == lateNight:
		return slotName + " SPIN"
	case cond == "clear":
		return s.String() + " " + slotName
	default:
		return conditionWords[cond] + " " + slotName
	}
}

func conditionBucket(wmoCode int) string {
	switch {
	case wmoCode <= 1:
		return "clear"
	case wmoCode <= 3:
		return "cloudy"
	case wmoCode <= 12:
		return "fog"
	case wmoCode <= 29:
		return "rain"
	case wmoCode <= 35:
		return "storm"
	case wmoCode <= 39:
		return "snow"
	case wmoCode <= 48:
		return "fog"
	case wmoCode <= 70:
		return "rain"
	case wmoCode <= 79:
		return "snow"
	case wmoCode <= 84:
		return "rain"
	case wmoCode <= 86:
		return "snow"
	default:
		return "storm"
	}
}

var vibeStyles = map[string]map[season.Season][]string{
	"clear": {
		season.Spring: {"Indie Pop", "Folk", "Pop", "Psychedelic Rock", "Soft Rock"},
		season.Summer: {"Funk", "Soul", "Reggae", "Latin", "Disco", "Afrobeat", "R&B"},
		season.Fall:   {"Folk", "Country", "Singer/Songwriter", "Americana", "Blues"},
		season.Winter: {"Classical", "Jazz", "Chamber Jazz", "Neo-Classical", "Piano"},
	},
	"cloudy": {
		season.Spring: {"Indie Rock", "Dream Pop", "Shoegaze", "Alternative Rock"},
		season.Summer: {"Indie Rock", "Alternative Rock", "Lo-Fi", "Dream Pop"},
		season.Fall:   {"Post Bop", "Chamber Jazz", "Slowcore", "Indie Folk", "Blues"},
		season.Winter: {"Ambient", "Post Bop", "Contemporary Jazz", "Modern Classical"},
	},
	"rain": {
		season.Spring: {"Jazz", "Bossa Nova", "Blues", "Ambient", "Soul"},
		season.Summer: {"Jazz", "Bossa Nova", "Blues", "Ambient", "Soul"},
		season.Fall:   {"Jazz", "Blues", "Bossa Nova", "Ambient", "Post Bop"},
		season.Winter: {"Jazz", "Blues", "Ambient", "Classical", "Bossa Nova"},
	},
	"fog": {
		season.Spring: {"Ambient", "Post-Rock", "Shoegaze", "Dream Pop"},
		season.Summer: {"Ambient", "Post-Rock", "Shoegaze", "Dream Pop"},
		season.Fall:   {"Ambient", "Post-Rock", "Drone", "Dark Jazz"},
		season.Winter: {"Ambient", "Drone", "Modern Classical", "Dark Jazz"},
	},
	"snow": {
		season.Spring: {"Classical", "Folk", "Ambient", "Piano"},
		season.Summer: {"Classical", "Folk", "Ambient", "Piano"},
		season.Fall:   {"Classical", "Ambient", "Folk", "Piano", "Modern Classical"},
		season.Winter: {"Classical", "Ambient", "Piano", "Modern Classical", "Neo-Classical"},
	},
	"storm": {
		season.Spring: {"Blues", "Rock", "Electronic", "Noise Rock"},
		season.Summer: {"Blues", "Rock", "Electronic", "Noise Rock"},
		season.Fall:   {"Blues", "Heavy Metal", "Hard Rock", "Electronic"},
		season.Winter: {"Blues", "Heavy Metal", "Hard Rock", "Electronic", "Industrial"},
	},
}

func stylesFor(wmoCode int, s season.Season) []string {
	cond := conditionBucket(wmoCode)
	if styles, ok := vibeStyles[cond][s]; ok {
		return styles
	}
	return vibeStyles["clear"][s]
}

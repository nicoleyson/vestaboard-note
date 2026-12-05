package main

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"

	"github.com/nicoleyson/vestaboard-note/internal/countdown"
	"github.com/nicoleyson/vestaboard-note/internal/holiday"
)

// scheduleEntry defines one scheduled job in config.yaml.
type scheduleEntry struct {
	// Command is the subcommand name, e.g. "weather".
	Command string `yaml:"command"`
	// Hour is the hour to run (0–23, in the configured timezone).
	Hour int `yaml:"hour"`
	// Minute is the minute to run.
	Minute int `yaml:"minute"`
	// RepeatMinutes, if > 0, repeats the job every N minutes from Hour
	// through UntilHour (inclusive).
	RepeatMinutes int `yaml:"repeat_minutes"`
	// UntilHour is the last hour to repeat within; requires RepeatMinutes.
	UntilHour int `yaml:"until_hour"`
	// Args are extra arguments passed to the subcommand.
	Args []string `yaml:"args"`
}

type config struct {
	Token              string               `yaml:"token"`
	Lat                float64              `yaml:"lat"`
	Lon                float64              `yaml:"lon"`
	ICalURLs           []string             `yaml:"ical_urls"`
	Countdowns         []countdown.Event    `yaml:"countdowns"`
	DiscogsToken       string               `yaml:"discogs_token"`
	DiscogsUsername    string               `yaml:"discogs_username"`
	Timezone           string               `yaml:"timezone"`
	Schedule           []scheduleEntry      `yaml:"schedule"`
	HolidayObservances []holiday.Observance `yaml:"holiday_observances"`
	HolidayExclude     []string             `yaml:"holiday_exclude"`
}

// hasLocation reports whether a location was configured. A coordinate of
// exactly zero on one axis is valid (equator, prime meridian), so only the
// unset pair (0, 0) counts as missing.
func (c config) hasLocation() bool {
	return c.Lat != 0 || c.Lon != 0
}

func (c config) holidayOptions() holiday.Options {
	return holiday.Options{Observances: c.HolidayObservances, Exclude: c.HolidayExclude}
}

// configPath returns the config file location, overridable with
// VESTABOARD_CONFIG.
func configPath() string {
	if p := os.Getenv("VESTABOARD_CONFIG"); p != "" {
		return p
	}
	return "config.yaml"
}

func loadConfig(path string) (config, error) {
	f, err := os.Open(path)
	if err != nil {
		return config{}, fmt.Errorf("open config: %w", err)
	}
	defer f.Close()
	var cfg config
	if err := yaml.NewDecoder(f).Decode(&cfg); err != nil {
		return config{}, fmt.Errorf("parse config: %w", err)
	}
	return cfg, nil
}

package main

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"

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

// location is the configured timezone, or the machine's if none is set. An
// invalid timezone was already reported by validate.
func (c config) location() *time.Location {
	if c.Timezone == "" {
		return time.Local
	}
	loc, err := time.LoadLocation(c.Timezone)
	if err != nil {
		return time.Local
	}
	return loc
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

// loadConfig reads the config file. Problems that leave the rest of the
// file usable, such as unknown keys (usually typos) or malformed dates, are
// returned as warnings rather than errors so a running daemon is not taken
// down by a config edit.
func loadConfig(path string) (cfg config, warnings []string, err error) {
	f, err := os.Open(path)
	if err != nil {
		return config{}, nil, fmt.Errorf("open config: %w", err)
	}
	defer f.Close()
	if fi, err := f.Stat(); err == nil && runtime.GOOS != "windows" && fi.Mode().Perm()&0o077 != 0 {
		warnings = append(warnings, fmt.Sprintf("%s is readable by other users (mode %#o) and holds your tokens; run: chmod 600 %s", path, fi.Mode().Perm(), path))
	}

	dec := yaml.NewDecoder(f)
	dec.KnownFields(true)
	if err := dec.Decode(&cfg); err != nil {
		// yaml.v3 decodes everything it can before reporting a TypeError,
		// which is also how it reports unknown keys.
		var terr *yaml.TypeError
		if !errors.As(err, &terr) {
			return config{}, nil, fmt.Errorf("parse config: %w", err)
		}
		for _, msg := range terr.Errors {
			warnings = append(warnings, path+": "+msg)
		}
	}
	return cfg, append(warnings, cfg.validate()...), nil
}

// validate reports values that would silently never take effect.
func (c config) validate() []string {
	var warnings []string
	if c.Timezone != "" {
		if _, err := time.LoadLocation(c.Timezone); err != nil {
			warnings = append(warnings, fmt.Sprintf("timezone %q: %v; using local time", c.Timezone, err))
		}
	}
	for i, o := range c.HolidayObservances {
		if !validObservanceDate(o.Date) {
			warnings = append(warnings, fmt.Sprintf("holiday_observances[%d] %q: date %q is not MM-DD or YYYY-MM-DD", i, o.Name, o.Date))
		}
	}
	for i, u := range c.ICalURLs {
		if !strings.HasPrefix(u, "https://") {
			// Calendar URLs carry a secret token, so the warning names the
			// entry by index rather than quoting it.
			warnings = append(warnings, fmt.Sprintf("ical_urls[%d] is not https, so its secret token is sent unencrypted", i))
		}
	}
	for i, e := range c.Countdowns {
		if e.Date.IsZero() {
			warnings = append(warnings, fmt.Sprintf("countdowns[%d] %q: missing date", i, e.Label))
		}
	}
	return warnings
}

func validObservanceDate(s string) bool {
	if _, err := time.Parse(time.DateOnly, s); err == nil {
		return true
	}
	// Parse MM-DD against a leap year so 02-29 is accepted.
	_, err := time.Parse(time.DateOnly, "2024-"+s)
	return err == nil && len(s) == len("01-02")
}

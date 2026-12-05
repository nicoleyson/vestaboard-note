package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/holiday"
)

func at(h, m int) time.Time { return time.Date(2026, 3, 10, h, m, 0, 0, time.UTC) }

func TestDefaultScheduleCommandsExist(t *testing.T) {
	valid, err := validEntries(defaultSchedule)
	if err != nil {
		t.Fatalf("default schedule has invalid jobs: %v", err)
	}
	if len(valid) != len(defaultSchedule) {
		t.Fatalf("got %d valid jobs, want %d", len(valid), len(defaultSchedule))
	}
}

func TestValidEntriesDropsBadJobs(t *testing.T) {
	in := []scheduleEntry{
		{Command: "clock", Hour: 9},
		{Command: "nope", Hour: 9},
		{Command: "clock", Hour: 24},
		{Command: "clock", Hour: 10, RepeatMinutes: 5, UntilHour: 9},
	}
	valid, err := validEntries(in)
	if len(valid) != 1 || valid[0].Command != "clock" {
		t.Errorf("valid = %+v, want only the first clock job", valid)
	}
	for _, want := range []string{`unknown command "nope"`, "invalid time 24:00", "until_hour 9 must be between hour 10 and 23"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("error %v missing %q", err, want)
		}
	}
}

func TestIsDue(t *testing.T) {
	once := scheduleEntry{Command: "clock", Hour: 9, Minute: 15}
	repeat := scheduleEntry{Command: "clock", Hour: 8, RepeatMinutes: 30, UntilHour: 10}
	tests := []struct {
		name  string
		entry scheduleEntry
		now   time.Time
		want  bool
	}{
		{"exact match", once, at(9, 15), true},
		{"wrong minute", once, at(9, 16), false},
		{"wrong hour", once, at(10, 15), false},
		{"repeat start", repeat, at(8, 0), true},
		{"repeat mid", repeat, at(9, 30), true},
		{"repeat off-interval", repeat, at(9, 10), false},
		{"repeat last hour", repeat, at(10, 30), true},
		{"repeat before window", repeat, at(7, 30), false},
		{"repeat after window", repeat, at(11, 0), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isDue(tt.entry, tt.now); got != tt.want {
				t.Errorf("isDue = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestJobSchedulerFiresOncePerMinute(t *testing.T) {
	s := newJobScheduler([]scheduleEntry{
		{Command: "clock", Hour: 9, Minute: 0},
		{Command: "season", Hour: 9, Minute: 0},
		{Command: "tearoff", Hour: 10, Minute: 0},
	})
	if got := s.due(at(9, 0)); len(got) != 2 {
		t.Fatalf("first tick: got %d jobs, want 2", len(got))
	}
	if got := s.due(at(9, 0).Add(30 * time.Second)); len(got) != 0 {
		t.Fatalf("same minute: got %d jobs, want 0", len(got))
	}
	s.due(at(9, 5))
	if len(s.fired) != 0 {
		t.Errorf("fired entries not pruned: %v", s.fired)
	}
}

func TestEveryCommandHasCompletion(t *testing.T) {
	for _, shell := range shells {
		var buf bytes.Buffer
		if err := writeCompletion(&buf, shell); err != nil {
			t.Fatalf("%s: %v", shell, err)
		}
		for _, name := range append(commandNames(), patternChoices...) {
			if !strings.Contains(buf.String(), name) {
				t.Errorf("%s completion missing %q", shell, name)
			}
		}
	}
	if err := writeCompletion(&bytes.Buffer{}, "tcsh"); err == nil {
		t.Error("expected error for unknown shell")
	}
}

func TestCommandNamesUnique(t *testing.T) {
	names := commandNames()
	sorted := slices.Clone(names)
	slices.Sort(sorted)
	if len(slices.Compact(sorted)) != len(names) {
		t.Errorf("duplicate command names: %v", names)
	}
}

func TestRequirements(t *testing.T) {
	located := config{Lat: 51.5, Lon: 0}
	tests := []struct {
		cmd  string
		cfg  config
		want bool // true if requirements are met
	}{
		{"clock", config{}, true},
		{"weather", config{}, false},
		{"weather", located, true}, // prime meridian is a real location
		{"calendar", located, false},
		{"calendar", config{ICalURLs: []string{"x"}}, true},
		{"discogs", located, false},
		{"discogs", config{DiscogsToken: "t", DiscogsUsername: "u"}, false},
		{"discogs", config{DiscogsToken: "t", DiscogsUsername: "u", Lat: 1}, true},
	}
	for _, tt := range tests {
		cmd, ok := lookupCommand(tt.cmd)
		if !ok {
			t.Fatalf("unknown command %q", tt.cmd)
		}
		if got := cmd.check(tt.cfg) == nil; got != tt.want {
			t.Errorf("%s requires(%+v) ok=%v, want %v", tt.cmd, tt.cfg, got, tt.want)
		}
	}
}

func fakeCommand(out display, err error) boardCommand {
	return boardCommand{
		name: "fake",
		run:  func(context.Context, request) (display, error) { return out, err },
	}
}

func withHolidays(t *testing.T, lines [3]string, trivial bool, err error) *int {
	t.Helper()
	calls := new(int)
	orig := holidays
	holidays = &holidayCache{fetch: func(context.Context, time.Time, float64, float64, holiday.Options) ([3]string, bool, error) {
		*calls++
		return lines, trivial, err
	}}
	t.Cleanup(func() { holidays = orig })
	return calls
}

func TestProduce(t *testing.T) {
	plain := [3]string{"A", "B", "C"}
	sign := [3]string{"HAPPY", "HOLIDAY", "!"}
	cfg := config{Lat: 1, Lon: 1}
	now := at(9, 0)

	t.Run("passes lines through", func(t *testing.T) {
		withHolidays(t, sign, true, nil)
		lines, overridden, err := produce(t.Context(), fakeCommand(display{lines: plain}, nil), cfg, runOptions{}, now)
		if err != nil || overridden || lines != plain {
			t.Errorf("got %v %v %v", lines, overridden, err)
		}
	})
	t.Run("skips trivial with flag", func(t *testing.T) {
		withHolidays(t, sign, true, nil)
		_, _, err := produce(t.Context(), fakeCommand(display{lines: plain, trivial: true}, nil), cfg, runOptions{skipTrivial: true}, now)
		if !errors.Is(err, errSkipped) {
			t.Errorf("err = %v, want errSkipped", err)
		}
	})
	t.Run("holiday overrides", func(t *testing.T) {
		calls := withHolidays(t, sign, false, nil)
		for range 2 {
			lines, overridden, err := produce(t.Context(), fakeCommand(display{lines: plain}, nil), cfg, runOptions{}, now)
			if err != nil || !overridden || lines != sign {
				t.Errorf("got %v %v %v", lines, overridden, err)
			}
		}
		if *calls != 1 {
			t.Errorf("holiday fetched %d times, want 1 (cached)", *calls)
		}
	})
	t.Run("holiday lookup error ignored", func(t *testing.T) {
		withHolidays(t, sign, false, errors.New("offline"))
		lines, overridden, err := produce(t.Context(), fakeCommand(display{lines: plain}, nil), cfg, runOptions{}, now)
		if err != nil || overridden || lines != plain {
			t.Errorf("got %v %v %v", lines, overridden, err)
		}
	})
	t.Run("command error wrapped", func(t *testing.T) {
		withHolidays(t, sign, true, nil)
		boom := errors.New("boom")
		if _, _, err := produce(t.Context(), fakeCommand(display{}, boom), cfg, runOptions{}, now); !errors.Is(err, boom) {
			t.Errorf("err = %v, want boom", err)
		}
	})
	t.Run("missing requirement", func(t *testing.T) {
		cmd, _ := lookupCommand("weather")
		if _, _, err := produce(t.Context(), cmd, config{}, runOptions{}, now); err == nil {
			t.Error("expected error without location")
		}
	})
}

func TestParseArgs(t *testing.T) {
	pattern, _ := lookupCommand("pattern")
	rain, _ := lookupCommand("rain")
	tests := []struct {
		name    string
		cmd     boardCommand
		args    []string
		want    runOptions
		wantErr string
	}{
		{"none", rain, nil, runOptions{}, ""},
		{"double dash", rain, []string{"--skip-trivial"}, runOptions{skipTrivial: true}, ""},
		{"single dash", rain, []string{"-skip-trivial"}, runOptions{skipTrivial: true}, ""},
		{"operand then flag", pattern, []string{"hearts", "--skip-trivial"}, runOptions{skipTrivial: true, operand: "hearts"}, ""},
		{"flag then operand", pattern, []string{"--skip-trivial", "hearts"}, runOptions{skipTrivial: true, operand: "hearts"}, ""},
		{"typo flag", rain, []string{"--skip-trivia"}, runOptions{}, "flag provided but not defined"},
		{"operand not accepted", rain, []string{"extra"}, runOptions{}, `unexpected argument "extra"`},
		{"two operands", pattern, []string{"hearts", "stripes"}, runOptions{}, `unexpected argument "stripes"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseArgs(tt.cmd, tt.args, io.Discard)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("err = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Errorf("got %+v, %v; want %+v", got, err, tt.want)
			}
		})
	}
}

func TestParseArgsHelp(t *testing.T) {
	pattern, _ := lookupCommand("pattern")
	var out bytes.Buffer
	if _, err := parseArgs(pattern, []string{"-h"}, &out); !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("err = %v, want ErrHelp", err)
	}
	for _, want := range []string{"usage: note pattern [flags] [name]", "-skip-trivial"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("help missing %q:\n%s", want, out.String())
		}
	}
}

func TestValidEntriesRejectsBadArgs(t *testing.T) {
	_, err := validEntries([]scheduleEntry{{Command: "rain", Hour: 9, Args: []string{"--skip-trivia"}}})
	if err == nil || !strings.Contains(err.Error(), "skip-trivia") {
		t.Errorf("err = %v", err)
	}
}

func TestMovieMode(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("VESTABOARD_CONFIG", filepath.Join(dir, "config.yaml"))
	now := at(20, 0)
	var out bytes.Buffer

	if _, active := movieModeUntil(now); active {
		t.Fatal("active before enabling")
	}
	if err := runMovie(&out, []string{"90m"}, now); err != nil {
		t.Fatal(err)
	}
	until, active := movieModeUntil(now)
	if !active || !until.Equal(now.Add(90*time.Minute)) {
		t.Fatalf("until=%v active=%v", until, active)
	}
	if _, active := movieModeUntil(now.Add(2 * time.Hour)); active {
		t.Error("still active after deadline")
	}
	if err := runMovie(&out, []string{"off"}, now); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(movieModePath()); !os.IsNotExist(err) {
		t.Errorf("state file not removed: %v", err)
	}
	if err := runMovie(&out, []string{"-5m"}, now); !errors.Is(err, errMovieUsage) {
		t.Errorf("err = %v, want usage", err)
	}
}

func TestLoadConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	data := "token: abc\nlat: 40.7\nlon: -74\nschedule:\n  - command: clock\n    hour: 9\n"
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, warnings, err := loadConfig(path)
	if err != nil || len(warnings) != 0 {
		t.Fatalf("err=%v warnings=%v", err, warnings)
	}
	if cfg.Token != "abc" || cfg.Lat != 40.7 || len(cfg.Schedule) != 1 {
		t.Errorf("cfg = %+v", cfg)
	}
	if _, _, err := loadConfig(filepath.Join(t.TempDir(), "missing.yaml")); err == nil {
		t.Error("expected error for missing file")
	}
}

func TestLoadConfigWarnsButKeepsGoodValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	data := `token: abc
ical_url: https://example.com/cal.ics
timezone: Mars/Olympus
holiday_observances:
  - name: OK
    date: "06-14"
  - name: LEAP
    date: "02-29"
  - name: ONCE
    date: "2027-08-21"
  - name: TYPO
    date: "6-14"
  - name: BAD
    date: "13-01"
`
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, warnings, err := loadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Token != "abc" || len(cfg.HolidayObservances) != 5 {
		t.Errorf("known fields not decoded: %+v", cfg)
	}
	got := strings.Join(warnings, "\n")
	for _, want := range []string{"field ical_url not found", `timezone "Mars/Olympus"`, `"TYPO"`, `"BAD"`} {
		if !strings.Contains(got, want) {
			t.Errorf("warnings missing %q:\n%s", want, got)
		}
	}
	for _, unwanted := range []string{`"OK"`, `"LEAP"`, `"ONCE"`} {
		if strings.Contains(got, unwanted) {
			t.Errorf("unexpected warning for %s:\n%s", unwanted, got)
		}
	}
}

func TestConfigLocation(t *testing.T) {
	if got := (config{}).location(); got != time.Local {
		t.Errorf("no timezone: location = %v, want Local", got)
	}
	if got := (config{Timezone: "Not/AZone"}).location(); got != time.Local {
		t.Errorf("bad timezone: location = %v, want Local", got)
	}
	if got := (config{Timezone: "Asia/Tokyo"}).location().String(); got != "Asia/Tokyo" {
		t.Errorf("location = %v, want Asia/Tokyo", got)
	}
}

func TestExampleConfigIsClean(t *testing.T) {
	// Load a private copy: git checks the example out world-readable.
	data, err := os.ReadFile("../../config.yaml.example")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, warnings, err := loadConfig(path)
	if err != nil || len(warnings) != 0 {
		t.Errorf("err=%v warnings=%v", err, warnings)
	}
	valid, err := validEntries(cfg.Schedule)
	if err != nil || len(valid) == 0 {
		t.Errorf("example schedule: %d valid, err=%v", len(valid), err)
	}
}

func TestRunUsageErrors(t *testing.T) {
	t.Setenv("VESTABOARD_CONFIG", filepath.Join(t.TempDir(), "missing.yaml"))
	var out bytes.Buffer
	if err := run(t.Context(), nil, &out, &out); err == nil || !strings.Contains(err.Error(), "usage") {
		t.Errorf("no args: %v", err)
	}
	if err := run(t.Context(), []string{"completion", "zsh"}, &out, &out); err != nil {
		t.Errorf("completion: %v", err)
	}
	if err := run(t.Context(), []string{"weather"}, &out, &out); err == nil {
		t.Error("expected missing-config error")
	}
	if err := run(t.Context(), []string{"pattern", "-h"}, &out, &out); err != nil {
		t.Errorf("help should not need config: %v", err)
	}
	var uerr *usageError
	if err := run(t.Context(), []string{"rain", "--skip-trivia"}, &out, &out); !errors.As(err, &uerr) {
		t.Errorf("typo flag: err = %v, want usageError", err)
	}
}

func TestStatusWithoutConfigSkipsNetworkCommands(t *testing.T) {
	var out bytes.Buffer
	runStatus(t.Context(), &out, config{}, at(9, 0))
	for _, cmd := range boardCommands {
		if !strings.Contains(out.String(), cmd.name) {
			t.Errorf("status missing %q", cmd.name)
		}
	}
	if !strings.Contains(out.String(), "weather      skipped (lat and lon required)") {
		t.Errorf("weather not skipped:\n%s", out.String())
	}
}

func TestRunBatchSendsSequentiallyWithGap(t *testing.T) {
	log.SetOutput(io.Discard)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	t.Setenv("VESTABOARD_CONFIG", filepath.Join(t.TempDir(), "config.yaml"))
	withHolidays(t, [3]string{}, true, nil)
	var events []string
	origSend := send
	send = func(context.Context, config, [3]string) error {
		events = append(events, "send")
		return nil
	}
	t.Cleanup(func() { send = origSend })
	origPause := pause
	pause = func(_ context.Context, d time.Duration) error {
		if d < 15*time.Second {
			t.Errorf("gap %v shorter than API rate limit", d)
		}
		events = append(events, "sleep")
		return nil
	}
	t.Cleanup(func() { pause = origPause })

	jobs := []scheduleEntry{
		{Command: "clock"},
		{Command: "weather"}, // fails: no location, so no send and no gap after it
		{Command: "season"},
		{Command: "tearoff"},
	}
	runBatch(t.Context(), jobs, config{Token: "t"}, at(9, 0))

	want := []string{"send", "sleep", "send", "sleep", "send"}
	if !slices.Equal(events, want) {
		t.Errorf("events = %v, want %v", events, want)
	}
}

func TestRunBatchStopsOnCancel(t *testing.T) {
	t.Setenv("VESTABOARD_CONFIG", filepath.Join(t.TempDir(), "config.yaml"))
	log.SetOutput(io.Discard)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	withHolidays(t, [3]string{}, true, nil)
	sends := 0
	origSend := send
	send = func(context.Context, config, [3]string) error { sends++; return nil }
	t.Cleanup(func() { send = origSend })

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	runBatch(ctx, []scheduleEntry{{Command: "clock"}, {Command: "season"}}, config{Token: "t"}, at(9, 0))
	if sends != 1 {
		t.Errorf("sends = %d, want 1 (stop at the gap after cancel)", sends)
	}
}

func TestSleepCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := sleep(ctx, time.Hour); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want Canceled", err)
	}
	if err := sleep(t.Context(), time.Millisecond); err != nil {
		t.Errorf("err = %v", err)
	}
}

func TestLoadConfigSecurityWarnings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	data := "token: abc\nical_urls:\n  - https://example.com/a.ics\n  - http://example.com/private-SECRET/b.ics\n"
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o644); err != nil { // umask may have narrowed it
		t.Fatal(err)
	}
	_, warnings, err := loadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(warnings, "\n")
	for _, want := range []string{"readable by other users", "chmod 600", "ical_urls[1] is not https"} {
		if !strings.Contains(got, want) {
			t.Errorf("warnings missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "ical_urls[0]") || strings.Contains(got, "SECRET") {
		t.Errorf("warnings flag the https feed or leak the URL:\n%s", got)
	}

	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	_, warnings, _ = loadConfig(path)
	if got := strings.Join(warnings, "\n"); strings.Contains(got, "readable by other users") {
		t.Errorf("0600 config still warned:\n%s", got)
	}
}

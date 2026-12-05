package main

import (
	"bytes"
	"context"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/boardtest"
	"github.com/nicoleyson/vestaboard-note/internal/holiday"
)

// useConfig writes a private config file and points the app at it.
func useConfig(t *testing.T, yaml string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VESTABOARD_CONFIG", path)
}

// captureSends replaces send and returns every board it is asked to send.
func captureSends(t *testing.T) *[][3]string {
	t.Helper()
	var sent [][3]string
	orig := send
	send = func(_ context.Context, _ config, lines [3]string) error {
		sent = append(sent, lines)
		return nil
	}
	t.Cleanup(func() { send = orig })
	return &sent
}

const offlineConfig = `token: abc
countdowns:
  - label: LAUNCH
    date: "2099-01-01T00:00:00Z"
`

// Every command that needs no network renders a full board and sends it.
func TestRunOfflineCommands(t *testing.T) {
	useConfig(t, offlineConfig)
	for _, args := range [][]string{
		{"clock"}, {"tearoff"}, {"season"}, {"moonphase"}, {"weekprogress"},
		{"countdown"}, {"pattern"}, {"pattern", "stripes"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			sent := captureSends(t)
			if err := run(t.Context(), args, io.Discard, io.Discard); err != nil {
				t.Fatal(err)
			}
			if len(*sent) != 1 {
				t.Fatalf("sent %d boards, want 1", len(*sent))
			}
			boardtest.Check(t, (*sent)[0])
		})
	}
}

func TestRunRefusesWithoutToken(t *testing.T) {
	useConfig(t, "lat: 1\nlon: 1\n")
	sent := captureSends(t)
	if err := run(t.Context(), []string{"clock"}, io.Discard, io.Discard); err == nil || !strings.Contains(err.Error(), "token") {
		t.Errorf("err = %v, want a missing-token error", err)
	}
	if len(*sent) != 0 {
		t.Errorf("sent %d boards without a token", len(*sent))
	}
}

func TestRunSkipsInMovieMode(t *testing.T) {
	useConfig(t, offlineConfig)
	if err := runMovie(io.Discard, []string{"1h"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	sent := captureSends(t)
	var out bytes.Buffer
	if err := run(t.Context(), []string{"clock"}, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	if len(*sent) != 0 || !strings.Contains(out.String(), "movie mode") {
		t.Errorf("sent %d boards, output %q; want none and a movie-mode note", len(*sent), out.String())
	}
}

func TestRunLogsTimestampedInvocation(t *testing.T) {
	useConfig(t, offlineConfig+"timezone: Asia/Tokyo\n")
	captureSends(t)
	var logs bytes.Buffer
	if err := run(t.Context(), []string{"clock"}, io.Discard, &logs); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(logs.String(), " JST note ") || !strings.Contains(logs.String(), " clock ") {
		t.Errorf("log line %q lacks a Tokyo timestamp or the command", logs.String())
	}
}

func TestPatternCurrent(t *testing.T) {
	t.Run("needs a location", func(t *testing.T) {
		useConfig(t, offlineConfig)
		captureSends(t)
		if err := run(t.Context(), []string{"pattern", "current"}, io.Discard, io.Discard); err == nil {
			t.Error("pattern current without lat/lon succeeded")
		}
	})
	t.Run("themes for the holiday", func(t *testing.T) {
		useConfig(t, offlineConfig+"lat: 40.7\nlon: -74\n")
		withHolidays(t, [3]string{}, true, nil) // no holiday sign override
		var asked int
		orig := holidayToday
		holidayToday = func(context.Context, time.Time, float64, float64, holiday.Options) (string, error) {
			asked++
			return "Christmas Day", nil
		}
		t.Cleanup(func() { holidayToday = orig })
		sent := captureSends(t)
		if err := run(t.Context(), []string{"pattern", "current"}, io.Discard, io.Discard); err != nil {
			t.Fatal(err)
		}
		if asked != 1 || len(*sent) != 1 {
			t.Fatalf("holiday asked %d times, sent %d boards; want 1 and 1", asked, len(*sent))
		}
		boardtest.Check(t, (*sent)[0])
	})
}

// A cancelled daemon returns promptly instead of sleeping to the next minute.
func TestRunDaemonStopsWhenCancelled(t *testing.T) {
	log.SetOutput(io.Discard)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	captureSends(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	done := make(chan struct{})
	go func() {
		runDaemon(ctx, config{Token: "abc"})
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("runDaemon did not return after cancel")
	}
}

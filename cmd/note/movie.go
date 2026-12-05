package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const defaultMovieDuration = 2 * time.Hour

var errMovieUsage = errors.New("usage: note movie [duration (e.g. 2h, 90m) | off | status]")

// movieModePath stores the movie-mode deadline next to the config file.
func movieModePath() string {
	return filepath.Join(filepath.Dir(configPath()), ".movie-mode-until")
}

// movieModeUntil reports the movie-mode deadline and whether it is still in
// effect at now.
func movieModeUntil(now time.Time) (time.Time, bool) {
	data, err := os.ReadFile(movieModePath())
	if err != nil {
		return time.Time{}, false
	}
	until, err := time.Parse(time.RFC3339, strings.TrimSpace(string(data)))
	return until, err == nil && now.Before(until)
}

func runMovie(w io.Writer, args []string, now time.Time) error {
	path := movieModePath()
	arg := ""
	if len(args) > 0 {
		arg = args[0]
	}
	switch arg {
	case "off":
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("movie: clear mode: %w", err)
		}
		fmt.Fprintln(w, "Movie mode off; scheduled display updates are enabled.")
		return nil
	case "status":
		if until, active := movieModeUntil(now); active {
			fmt.Fprintf(w, "Movie mode on until %s.\n", until.Local().Format(time.RFC1123))
		} else {
			fmt.Fprintln(w, "Movie mode off.")
		}
		return nil
	}

	duration := defaultMovieDuration
	if arg != "" {
		d, err := time.ParseDuration(arg)
		if err != nil || d <= 0 {
			return errMovieUsage
		}
		duration = d
	}
	until := now.Add(duration)
	if err := os.WriteFile(path, []byte(until.Format(time.RFC3339)+"\n"), 0o600); err != nil {
		return fmt.Errorf("movie: save mode: %w", err)
	}
	fmt.Fprintf(w, "Movie mode on for %s, until %s.\n", duration, until.Local().Format(time.RFC1123))
	return nil
}

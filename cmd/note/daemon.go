package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"strings"
	"sync"
	"time"
)

var defaultSchedule = []scheduleEntry{
	{Command: "weather", Hour: 8, Minute: 0, RepeatMinutes: 30, UntilHour: 19},
	{Command: "uv", Hour: 9, Minute: 0, Args: []string{"--skip-trivial"}},
	{Command: "weekprogress", Hour: 10, Minute: 0},
	{Command: "pollen", Hour: 11, Minute: 0, Args: []string{"--skip-trivial"}},
	{Command: "rain", Hour: 12, Minute: 0, Args: []string{"--skip-trivial"}},
	{Command: "calendar", Hour: 13, Minute: 0},
	{Command: "dewpoint", Hour: 14, Minute: 0, Args: []string{"--skip-trivial"}},
	{Command: "season", Hour: 15, Minute: 0},
	{Command: "holiday", Hour: 16, Minute: 0},
	{Command: "air", Hour: 17, Minute: 0, Args: []string{"--skip-trivial"}},
	{Command: "suntime", Hour: 18, Minute: 0},
	{Command: "satellites", Hour: 19, Minute: 0, Args: []string{"--skip-trivial"}},
	{Command: "holiday", Hour: 20, Minute: 0},
	{Command: "moonphase", Hour: 21, Minute: 0},
	{Command: "season", Hour: 22, Minute: 0},
	{Command: "tearoff", Hour: 23, Minute: 0},
	{Command: "tearoff", Hour: 0, Minute: 0},
}

// validEntries returns the schedule entries the daemon can run and an error
// describing each one it dropped, so a typo in config.yaml is reported at
// startup rather than silently failing every day.
func validEntries(schedule []scheduleEntry) ([]scheduleEntry, error) {
	var (
		valid []scheduleEntry
		errs  []error
	)
	for i, e := range schedule {
		var err error
		cmd, known := lookupCommand(e.Command)
		switch {
		case !known:
			err = fmt.Errorf("schedule[%d]: unknown command %q", i, e.Command)
		case e.Hour < 0 || e.Hour > 23 || e.Minute < 0 || e.Minute > 59:
			err = fmt.Errorf("schedule[%d] %s: invalid time %02d:%02d", i, e.Command, e.Hour, e.Minute)
		case e.RepeatMinutes < 0 || e.RepeatMinutes > 60:
			err = fmt.Errorf("schedule[%d] %s: repeat_minutes %d out of range 0-60", i, e.Command, e.RepeatMinutes)
		case e.RepeatMinutes > 0 && (e.UntilHour < e.Hour || e.UntilHour > 23):
			err = fmt.Errorf("schedule[%d] %s: until_hour %d must be between hour %d and 23", i, e.Command, e.UntilHour, e.Hour)
		default:
			if _, perr := parseArgs(cmd, e.Args, io.Discard); perr != nil {
				err = fmt.Errorf("schedule[%d] %s: args %q: %w", i, e.Command, e.Args, perr)
			}
		}
		if err != nil {
			errs = append(errs, err)
			continue
		}
		valid = append(valid, e)
	}
	return valid, errors.Join(errs...)
}

func isDue(entry scheduleEntry, now time.Time) bool {
	h, m := now.Hour(), now.Minute()
	if entry.RepeatMinutes > 0 {
		if h < entry.Hour || h > entry.UntilHour {
			return false
		}
		return m%entry.RepeatMinutes == 0
	}
	return h == entry.Hour && m == entry.Minute
}

// jobScheduler tracks which jobs already fired so a job runs at most once
// per minute even if the loop wakes more than once.
type jobScheduler struct {
	schedule []scheduleEntry
	fired    map[string]time.Time
}

func newJobScheduler(schedule []scheduleEntry) *jobScheduler {
	return &jobScheduler{schedule: schedule, fired: make(map[string]time.Time)}
}

// due returns the jobs to start at now and records them as fired.
func (s *jobScheduler) due(now time.Time) []scheduleEntry {
	minute := now.Format("2006-01-02 15:04")
	var jobs []scheduleEntry
	for _, entry := range s.schedule {
		if !isDue(entry, now) {
			continue
		}
		key := minute + " " + entry.Command + " " + strings.Join(entry.Args, " ")
		if _, done := s.fired[key]; done {
			continue
		}
		s.fired[key] = now
		jobs = append(jobs, entry)
	}
	cutoff := now.Add(-2 * time.Minute)
	for k, t := range s.fired {
		if t.Before(cutoff) {
			delete(s.fired, k)
		}
	}
	return jobs
}

// runDaemon runs scheduled jobs until ctx is cancelled, then waits for any
// in-flight jobs to finish.
func runDaemon(ctx context.Context, cfg config) {
	loc := time.Local
	if cfg.Timezone != "" {
		// An invalid timezone was already reported by config validation.
		if l, err := time.LoadLocation(cfg.Timezone); err == nil {
			loc = l
		}
	}

	schedule := cfg.Schedule
	if len(schedule) == 0 {
		schedule = defaultSchedule
	}
	schedule, err := validEntries(schedule)
	if err != nil {
		log.Printf("daemon: ignoring invalid jobs:\n%v", err)
	}

	log.Printf("daemon: starting (timezone=%s, jobs=%d)", loc, len(schedule))
	sched := newJobScheduler(schedule)
	var wg sync.WaitGroup
	for {
		now := time.Now().In(loc)
		if jobs := sched.due(now); len(jobs) > 0 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				runBatch(ctx, jobs, cfg, now)
			}()
		}
		if err := sleep(ctx, time.Until(now.Truncate(time.Minute).Add(time.Minute))); err != nil {
			log.Printf("daemon: stopping; waiting for running jobs")
			wg.Wait()
			return
		}
	}
}

// sleep waits for d or until ctx is cancelled, returning ctx.Err() if so.
func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// sendGap spaces out sends within one minute; the Vestaboard Cloud API
// rejects messages sent less than 15 seconds apart.
const sendGap = 16 * time.Second

// pause is the wait between sends; tests replace it.
var pause = sleep

// runBatch runs the jobs due in one minute sequentially, in schedule order,
// so that they do not race each other to the board. The last job to send
// is the one left on display.
func runBatch(ctx context.Context, jobs []scheduleEntry, cfg config, now time.Time) {
	sent := false
	for _, job := range jobs {
		if sent && pause(ctx, sendGap) != nil {
			return
		}
		sent = runJob(ctx, job, cfg, now)
	}
}

// runJob runs one scheduled job and reports whether it sent to the board.
func runJob(ctx context.Context, job scheduleEntry, cfg config, now time.Time) bool {
	name := strings.TrimSpace(job.Command + " " + strings.Join(job.Args, " "))
	if until, active := movieModeUntil(now); active {
		log.Printf("daemon: %s skipped (movie mode until %s)", name, until.Format(time.RFC3339))
		return false
	}
	cmd, ok := lookupCommand(job.Command)
	if !ok {
		log.Printf("daemon: unknown command %q", job.Command)
		return false
	}
	opts, err := parseArgs(cmd, job.Args, io.Discard)
	if err != nil {
		log.Printf("daemon: %s: %v", name, err)
		return false
	}
	log.Printf("daemon: running %s", name)
	lines, overridden, err := produce(ctx, cmd, cfg, opts, now)
	if err != nil {
		log.Printf("daemon: %v", err)
		return false
	}
	if overridden {
		log.Printf("daemon: holiday today; showing holiday sign instead of %s", job.Command)
	}
	if err := send(ctx, cfg, lines); err != nil {
		log.Printf("daemon: %s send: %v", job.Command, err)
		return false
	}
	log.Printf("daemon: %s sent", job.Command)
	return true
}

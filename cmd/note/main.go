// Command note renders short notes (weather, calendar, holidays, art, ...)
// and sends them to a Vestaboard Note.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

// version is set at build time via -ldflags "-X main.version=<git-sha>".
var version = "dev"

func main() {
	// Cancel in-flight requests and stop the daemon on Ctrl-C or SIGTERM
	// (as sent by systemd).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	var uerr *usageError
	switch {
	case err == nil:
	case errors.As(err, &uerr):
		os.Exit(2) // already reported with usage text
	default:
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func usage() error {
	return fmt.Errorf("usage: note <%s>", strings.Join(commandNames(), "|"))
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return usage()
	}
	name, rest := args[0], args[1:]
	now := time.Now()

	// Commands that need no config.
	switch name {
	case "completion":
		shell := "bash"
		if len(rest) > 0 {
			shell = rest[0]
		}
		return writeCompletion(stdout, shell)
	case "movie":
		return runMovie(stdout, rest, now)
	}

	if name == "status" || name == "daemon" {
		if len(rest) > 0 {
			return fmt.Errorf("%s takes no arguments", name)
		}
		cfg, err := loadConfigReporting(stderr)
		if err != nil {
			return err
		}
		logInvocation(stderr, name, cfg, now.In(cfg.location()))
		if name == "status" {
			runStatus(ctx, stdout, cfg, now.In(cfg.location()))
		} else {
			runDaemon(ctx, cfg)
		}
		return nil
	}

	cmd, ok := lookupCommand(name)
	if !ok {
		return fmt.Errorf("unknown command %q\n%w", name, usage())
	}
	// Parse before loading config so -h and typos need no config file.
	opts, err := parseArgs(cmd, rest, stderr)
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	if err != nil {
		return err
	}
	cfg, err := loadConfigReporting(stderr)
	if err != nil {
		return err
	}
	logInvocation(stderr, name, cfg, now.In(cfg.location()))
	if cfg.Token == "" {
		return errors.New("token is required in config.yaml")
	}
	if until, active := movieModeUntil(now); active {
		fmt.Fprintf(stdout, "movie mode is on until %s; %s skipped\n", until.Local().Format(time.RFC1123), name)
		return nil
	}

	lines, overridden, err := produce(ctx, cmd, cfg, opts, now.In(cfg.location()))
	if errors.Is(err, errSkipped) {
		return nil
	}
	if err != nil {
		return err
	}
	if overridden {
		fmt.Fprintf(stdout, "Holiday today; showing holiday sign instead of %s.\n", name)
	}
	if err := send(ctx, cfg, lines); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "[%s]\n[%s]\n[%s]\n", lines[0], lines[1], lines[2])
	return nil
}

// loadConfigReporting loads the config and prints any warnings to w.
func loadConfigReporting(w io.Writer) (config, error) {
	cfg, warnings, err := loadConfig(configPath())
	for _, msg := range warnings {
		fmt.Fprintf(w, "warning: config: %s\n", msg)
	}
	return cfg, err
}

func logInvocation(w io.Writer, cmd string, cfg config, now time.Time) {
	source := "manual"
	if fi, err := os.Stdin.Stat(); err == nil && fi.Mode()&os.ModeCharDevice == 0 {
		source = "cron"
	}
	host, _ := os.Hostname()
	fmt.Fprintf(w, "%s note %s %s %s@%s lat=%.2f lon=%.2f\n", now.Format("2006-01-02 15:04 MST"), version, cmd, source, host, cfg.Lat, cfg.Lon)
}

package main

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"
)

// runStatus previews every board command without sending anything.
func runStatus(ctx context.Context, w io.Writer, cfg config, now time.Time) {
	fmt.Fprintf(w, "vestaboard-note status (build %s)\n", version)
	fmt.Fprintln(w, strings.Repeat("─", 50))
	for _, cmd := range boardCommands {
		if err := cmd.check(cfg); err != nil {
			fmt.Fprintf(w, "  %-12s skipped (%v)\n", cmd.name, err)
			continue
		}
		out, err := cmd.run(ctx, request{cfg: cfg, now: now})
		printLines(w, cmd.name, out.lines, err)
	}
}

func printLines(w io.Writer, label string, lines [3]string, err error) {
	if err != nil {
		fmt.Fprintf(w, "  %-12s error: %v\n", label, err)
		return
	}
	fmt.Fprintf(w, "  %-12s row1: %q\n", label, lines[0])
	fmt.Fprintf(w, "  %-12s row2: %q\n", "", lines[1])
	fmt.Fprintf(w, "  %-12s row3: %q\n", "", lines[2])
}

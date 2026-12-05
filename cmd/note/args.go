package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
)

// runOptions are the parsed arguments to a board command.
type runOptions struct {
	// skipTrivial sends nothing when the content is unremarkable.
	skipTrivial bool
	// operand is the optional positional argument, e.g. a pattern name.
	operand string
}

// usageError is a command-line mistake that has already been reported to
// the user along with usage text.
type usageError struct{ err error }

func (e *usageError) Error() string { return e.err.Error() }
func (e *usageError) Unwrap() error { return e.err }

// parseArgs parses a board command's arguments. Flags and the operand may
// appear in any order. Usage and errors are written to out; -h returns
// flag.ErrHelp and other mistakes return a *usageError.
func parseArgs(cmd boardCommand, args []string, out io.Writer) (runOptions, error) {
	var opts runOptions
	fs := flag.NewFlagSet(cmd.name, flag.ContinueOnError)
	fs.SetOutput(out)
	fs.BoolVar(&opts.skipTrivial, "skip-trivial", false, "send nothing when the content is unremarkable")
	fs.Usage = func() {
		operand := ""
		if cmd.operand != "" {
			operand = " [" + cmd.operand + "]"
		}
		fmt.Fprintf(out, "usage: note %s [flags]%s\n\n%s\n\nflags:\n", cmd.name, operand, cmd.desc)
		fs.PrintDefaults()
	}

	// flag stops at the first operand, so resume parsing after each one.
	var operands []string
	for {
		if err := fs.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return runOptions{}, err
			}
			return runOptions{}, &usageError{err}
		}
		if fs.NArg() == 0 {
			break
		}
		operands = append(operands, fs.Arg(0))
		args = fs.Args()[1:]
	}

	switch {
	case len(operands) == 0:
	case len(operands) == 1 && cmd.operand != "":
		opts.operand = operands[0]
	default:
		err := fmt.Errorf("%s: unexpected argument %q", cmd.name, operands[len(operands)-1])
		fmt.Fprintln(out, err)
		fs.Usage()
		return runOptions{}, &usageError{err}
	}
	return opts, nil
}

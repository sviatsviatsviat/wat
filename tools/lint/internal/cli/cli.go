// Package cli holds what the lint commands share: their exit codes, flags and
// printing.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

const (
	// ExitFindings is the exit code of a run that reports findings.
	ExitFindings = 1
	// ExitFailure is the exit code of a run that could not check.
	ExitFailure = 2
)

// Say prints a line; a failed write to the terminal has nowhere to be reported.
func Say(w io.Writer, a ...any) {
	_, _ = fmt.Fprintln(w, a...)
}

// Flags returns the flag set of the command name, which prints "usage: " with
// the command and synopsis to stderr.
func Flags(name, synopsis string, stderr io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		Say(stderr, "usage:", name, synopsis)
		fs.PrintDefaults()
	}
	return fs
}

// Parse parses args into fs. done reports that the command is to exit with code
// at once, after help or a wrong flag.
func Parse(fs *flag.FlagSet, args []string) (code int, done bool) {
	err := fs.Parse(args)
	if errors.Is(err, flag.ErrHelp) {
		return 0, true
	}
	if err != nil {
		return ExitFailure, true
	}
	return 0, false
}

// Main runs a command with the process's arguments and streams and exits with
// the code it returns.
func Main(run func(args []string, stdout, stderr io.Writer) int) {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

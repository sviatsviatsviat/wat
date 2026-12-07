package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

const (
	exitFindings = 1
	exitFailure  = 2
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run is the command with its arguments and output streams injected; it
// returns the exit code.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("classfile", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		say(stderr, "usage: classfile [-fix] [dir ...]")
		fs.PrintDefaults()
	}
	fix := fs.Bool("fix", false, "move each class, method and type to the file the rule names")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return exitFailure
	}
	roots := fs.Args()
	if len(roots) == 0 {
		roots = []string{"."}
	}
	dirs, err := packageDirs(roots)
	if err != nil {
		say(stderr, "classfile:", err)
		return exitFailure
	}
	if *fix {
		notes, err := fixDirs(dirs)
		for _, n := range notes {
			say(stderr, "not fixed:", n)
		}
		if err != nil {
			say(stderr, "classfile:", err)
			return exitFailure
		}
	}
	remaining, err := findAll(dirs)
	if err != nil {
		say(stderr, "classfile:", err)
		return exitFailure
	}
	for _, r := range remaining {
		say(stdout, r)
	}
	if len(remaining) > 0 {
		return exitFindings
	}
	return 0
}

// say prints a line; a failed write to the terminal has nowhere to be reported.
func say(w io.Writer, a ...any) {
	_, _ = fmt.Fprintln(w, a...)
}

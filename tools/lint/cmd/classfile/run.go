package main

import (
	"fmt"
	"io"

	"github.com/sviatsviatsviat/wat/tools/lint/classfile"
	"github.com/sviatsviatsviat/wat/tools/lint/internal/cli"
	"github.com/sviatsviatsviat/wat/tools/lint/internal/mover"
)

// run is the command with its arguments and output streams injected; it
// returns the exit code.
func run(args []string, stdout, stderr io.Writer) int {
	fs := cli.Flags("classfile", "[-fix] [dir ...]", stderr)
	fix := fs.Bool("fix", false, "move each class, method and type to the file the rule names")
	if code, done := cli.Parse(fs, args); done {
		return code
	}
	roots := fs.Args()
	if len(roots) == 0 {
		roots = []string{"."}
	}
	dirs, err := packageDirs(roots)
	if err != nil {
		cli.Say(stderr, "classfile:", err)
		return cli.ExitFailure
	}
	if *fix {
		notes, err := fixDirs(dirs)
		for _, n := range notes {
			cli.Say(stderr, "not fixed:", n)
		}
		if err != nil {
			cli.Say(stderr, "classfile:", err)
			return cli.ExitFailure
		}
	}
	remaining, err := findAll(dirs)
	if err != nil {
		cli.Say(stderr, "classfile:", err)
		return cli.ExitFailure
	}
	for _, r := range remaining {
		cli.Say(stdout, r)
	}
	if len(remaining) > 0 {
		return cli.ExitFindings
	}
	return 0
}

// findAll returns the findings of every directory as file:line:column:
// message lines.
func findAll(dirs []string) ([]string, error) {
	var out []string
	for _, path := range dirs {
		d, err := mover.Load(path)
		if err != nil {
			return nil, err
		}
		for _, f := range detect(d) {
			out = append(out, fmt.Sprintf("%s: %s", d.Position(f.Pos), f.Message))
		}
	}
	return out, nil
}

// fixDirs moves declarations until no finding can be repaired, and returns the
// reasons some moves were left for a manual change.
func fixDirs(dirs []string) ([]string, error) {
	var notes []string
	for range maxPasses {
		p := mover.NewPlan()
		for _, path := range dirs {
			d, err := mover.Load(path)
			if err != nil {
				return nil, err
			}
			for _, f := range detect(d) {
				p.Offer(d, f.Pos, f.Moves)
			}
		}
		var changed bool
		var err error
		notes, changed, err = p.Apply()
		if err != nil || !changed {
			return notes, err
		}
	}
	return notes, nil
}

// maxPasses bounds the repair loop: a move can make its target a class file
// with foreign types, which the next pass moves in turn.
const maxPasses = 10

// detect is the detection over every package of the directory.
func detect(d *mover.Dir) []classfile.Finding {
	var out []classfile.Finding
	for _, g := range d.Packages() {
		out = append(out, classfile.Detect(d.FileSet(), g)...)
	}
	return out
}

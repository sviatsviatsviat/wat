package main

import (
	"fmt"
	"io"

	"github.com/sviatsviatsviat/wat/tools/lint/classfile"
	"github.com/sviatsviatsviat/wat/tools/lint/internal/cli"
	"github.com/sviatsviatsviat/wat/tools/lint/internal/mover"
)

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

const maxPasses = 10

func detect(d *mover.Dir) []classfile.Finding {
	var out []classfile.Finding
	for _, g := range d.Packages() {
		out = append(out, classfile.Detect(d.FileSet(), g)...)
	}
	return out
}

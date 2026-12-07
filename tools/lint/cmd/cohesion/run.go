package main

import (
	"fmt"
	"go/token"
	"io"
	"path/filepath"
	"slices"

	"github.com/sviatsviatsviat/wat/tools/lint/cohesion"
	"github.com/sviatsviatsviat/wat/tools/lint/internal/cli"
	"github.com/sviatsviatsviat/wat/tools/lint/internal/mover"
)

// run is the command with its arguments and output streams injected; it
// returns the exit code.
func run(args []string, stdout, stderr io.Writer) int {
	fs := cli.Flags("cohesion", "[-fix] [-cross] [-min-helpers n] [-min-lines n] [dir]", stderr)
	fix := fs.Bool("fix", false, "move the declarations of each unit into its file")
	cross := fs.Bool("cross", false, "report too the exported funcs that one func of another package alone uses")
	var limits cohesion.Limits
	fs.IntVar(&limits.MinHelpers, "min-helpers", 2, "helper funcs from which a unit needs its own file")
	fs.IntVar(&limits.MinLines, "min-lines", 40, "lines from which a unit with fewer helpers needs its own file")
	if code, done := cli.Parse(fs, args); done {
		return code
	}
	if fs.NArg() > 1 || limits.MinHelpers < 1 || limits.MinLines < 1 {
		fs.Usage()
		return cli.ExitFailure
	}
	dir := "."
	if fs.NArg() == 1 {
		dir = fs.Arg(0)
	}
	findings, err := cohesion.Find(dir, limits)
	if err == nil && *fix {
		var notes []string
		notes, err = fixAll(findings)
		for _, n := range notes {
			cli.Say(stderr, "not fixed:", n)
		}
		if err == nil {
			findings, err = cohesion.Find(dir, limits)
		}
	}
	if err != nil {
		cli.Say(stderr, "cohesion:", err)
		return cli.ExitFailure
	}
	if !*cross {
		findings = slices.DeleteFunc(findings, func(f cohesion.Finding) bool { return f.Moves == nil })
	}
	for _, f := range findings {
		cli.Say(stdout, f)
	}
	if len(findings) > 0 {
		return cli.ExitFindings
	}
	return 0
}

// fixAll makes the moves of the findings in one pass, as moving a declaration
// between files changes no use, and returns the reasons some were left.
func fixAll(findings []cohesion.Finding) ([]string, error) {
	p := mover.NewPlan()
	dirs := map[string]*mover.Dir{}
	for _, f := range findings {
		if len(f.Moves) == 0 {
			continue
		}
		path := filepath.Dir(f.Pos.Filename)
		if dirs[path] == nil {
			d, err := mover.Load(path)
			if err != nil {
				return nil, err
			}
			dirs[path] = d
		}
		var pos token.Pos
		moves := make([]mover.Move, len(f.Moves))
		for i, m := range f.Moves {
			move, at, ok := dirs[path].MoveAt(filepath.Base(m.Path), m.Offset, m.Target, m.WholeGroup)
			if !ok {
				return nil, fmt.Errorf("%s: no declaration at offset %d", m.Path, m.Offset)
			}
			moves[i], pos = move, at
		}
		p.Offer(dirs[path], pos, moves)
	}
	notes, _, err := p.Apply()
	return notes, err
}

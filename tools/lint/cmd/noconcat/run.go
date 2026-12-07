package main

import (
	"io"

	"github.com/sviatsviatsviat/wat/tools/lint/internal/cli"
)

// run is the command with its arguments and output streams injected; it
// returns the exit code.
func run(args []string, stdout, stderr io.Writer) int {
	fs := cli.Flags("noconcat", "[-fix] [dir]", stderr)
	fix := fs.Bool("fix", false, "apply the fixes")
	if code, done := cli.Parse(fs, args); done {
		return code
	}
	dir, ok := cli.Dir(fs)
	if !ok {
		return cli.ExitFailure
	}
	findings, err := find(dir)
	// A fix can expose another finding, and two fixes of one place take a pass
	// each.
	for pass := 0; *fix && err == nil && pass < maxPasses; pass++ {
		var changed bool
		if changed, err = apply(findings); err != nil || !changed {
			break
		}
		findings, err = find(dir)
	}
	if err != nil {
		cli.Say(stderr, "noconcat:", err)
		return cli.ExitFailure
	}
	for _, f := range findings {
		cli.Say(stdout, f)
	}
	if len(findings) > 0 {
		return cli.ExitFindings
	}
	return 0
}

// maxPasses bounds the repair loop.
const maxPasses = 10

package main

import (
	"io"

	"github.com/sviatsviatsviat/wat/tools/lint/deadexport"
	"github.com/sviatsviatsviat/wat/tools/lint/internal/cli"
)

func main() {
	cli.Main(run)
}

// run is the command with its arguments and output streams injected; it
// returns the exit code.
func run(args []string, stdout, stderr io.Writer) int {
	fs := cli.Flags("deadexport", "[-skip dir]... [dir]", stderr)
	var skip []string
	fs.Func("skip", "report nothing in this directory of the module or below; repeatable", func(s string) error {
		skip = append(skip, s)
		return nil
	})
	if code, done := cli.Parse(fs, args); done {
		return code
	}
	if fs.NArg() > 1 {
		fs.Usage()
		return cli.ExitFailure
	}
	dir := "."
	if fs.NArg() == 1 {
		dir = fs.Arg(0)
	}
	findings, err := deadexport.Find(dir, skip...)
	if err != nil {
		cli.Say(stderr, "deadexport:", err)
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

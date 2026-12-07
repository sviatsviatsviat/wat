package main

import (
	"io"

	"github.com/sviatsviatsviat/wat/tools/lint/internal/cli"
)

func main() {
	cli.Main(run)
}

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

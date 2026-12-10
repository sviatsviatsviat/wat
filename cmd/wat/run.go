package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/alecthomas/kong"
)

// rootDescription is what "wat --help" says about the CLI as a whole.
const rootDescription = `wat — repository checks and agent hooks for Claude Code, GitHub Copilot and Cursor.

Commands that need a project search upward from the current directory for a .wat/ directory, which holds one <module>.toml file per enabled module. WAT_PROJECT_DIR names the directory that contains .wat/ and skips the search.

Exit codes:

	0  success, or a wat check with no findings
	1  invalid usage, a hook runtime or protocol error, a wat hook
	   that cannot load .wat/, or a wat check with findings
	2  a wat hook --fail-closed failure for Claude Code or Cursor,
	   or a host denial that uses exit 2
	3  runtime failure: no project, failed install, missing version
	   build info, invalid .wat/ configuration, or a wat check
	   whose check returned an error
	4  at least one wat doctor check failed`

// cli is the command line of wat: Kong selects the field of the command named
// on it, fills that command's flags and arguments and calls its Run.
type cli struct {
	Init    initCmd    `cmd:"" help:"create .wat/ with a config file for every module"`
	Install installCmd `cmd:"" help:"install the enabled modules' hooks into agent configs"`
	Hook    hookCmd    `cmd:"" help:"run the enabled modules' hooks for one agent event"`
	Check   checkCmd   `cmd:"" help:"run the checks enabled in .wat/"`
	Doctor  doctorCmd  `cmd:"" help:"verify the .wat/ project and the installed hook entries"`
	Version versionCmd `cmd:"" help:"print the wat module / CLI version"`
}

func run(args []string) int {
	parser := kong.Must(&cli{},
		kong.Name("wat"),
		kong.Description(rootDescription),
		kong.Writers(stdout, stderr),
	)
	parsed, err := parser.Parse(args)
	if err != nil {
		return usageError(parser, err)
	}
	err = parsed.Run()
	var code exitStatus
	switch {
	case err == nil:
		return exitOK
	case errors.As(err, &code):
		return int(code)
	default:
		_, _ = fmt.Fprintf(stderr, "wat: %v\n", err)
		return exitRuntimeFailure
	}
}

// usageError reports err on stderr, followed by the usage of the command it
// concerns when the arguments got that far, and returns exitUsage.
func usageError(parser *kong.Kong, err error) int {
	var parseErr *kong.ParseError
	if !errors.As(err, &parseErr) {
		_, _ = fmt.Fprintf(stderr, "wat: %v\n", err)
		return exitUsage
	}
	name := "wat"
	if command := parseErr.Context.Selected(); command != nil {
		name = fmt.Sprintf("wat %s", command.Name)
	}
	_, _ = fmt.Fprintf(stderr, "%s: %v\n\n", name, err)
	parser.Stdout = stderr
	if err := parseErr.Context.PrintUsage(false); err != nil {
		_, _ = fmt.Fprintf(stderr, "wat: print usage: %v\n", err)
	}
	return exitUsage
}

var stdout = io.Writer(os.Stdout)

var stderr = io.Writer(os.Stderr)

// CLI exit codes for the wat command.
const (
	exitOK             = 0
	exitUsage          = 1
	exitRuntimeFailure = 3
	exitCheckFailed    = 4
)

// status turns the exit code of a command's behavior into what Kong expects
// of Run: nil for exitOK, an exitStatus otherwise.
func status(code int) error {
	if code == exitOK {
		return nil
	}
	return exitStatus(code)
}

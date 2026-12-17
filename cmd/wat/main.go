package main

import (
	"fmt"
	"io"
	"os"

	"github.com/alecthomas/kong"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/checkcmd"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/doctorcmd"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hookcmd"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/initcmd"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/installcmd"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/versioncmd"
	corecli "github.com/sviatsviatsviat/wat/internal/core/cli"
	"github.com/sviatsviatsviat/wat/internal/hookapis/adapters/portableclaude"
	"github.com/sviatsviatsviat/wat/internal/hookapis/adapters/portablecopilot"
	"github.com/sviatsviatsviat/wat/internal/hookapis/adapters/portablecursor"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor"
)

func main() {
	commands := newCLI(initAgents(), os.Getwd, initModules, os.Stdout, os.Stderr)
	os.Exit(run(os.Args[1:], commands, os.Stdout, os.Stderr))
}

const rootDescription = `wat — repository checks and agent hooks for Claude Code, GitHub Copilot and Cursor.

Commands read .wat.json in the current directory, which configures the checks and hooks of every module; without it every module runs with its defaults. Run them in the repository root.

Exit codes:

	0  success
	1  invalid usage, a command error, or a wat check with findings
	2  a wat hook --fail-closed failure for Claude Code or Cursor,
	   or a host denial that uses exit 2
	4  at least one wat doctor check failed`

type cli struct {
	Init    initcmd.Cmd    `cmd:"" help:"create or update .wat.json with every module's effective settings"`
	Install installcmd.Cmd `cmd:"" help:"install the enabled modules' hooks into agent configs"`
	Hook    hookcmd.Cmd    `cmd:"" help:"run the enabled modules' hooks for one agent event"`
	Check   checkcmd.Cmd   `cmd:"" help:"run the checks enabled in .wat.json"`
	Doctor  doctorcmd.Cmd  `cmd:"" noproject:"" help:"verify the .wat.json project and the installed hook entries"`
	Version versioncmd.Cmd `cmd:"" noproject:"" help:"print the wat module / CLI version"`
	loadErr error
	result  int
}

func run(args []string, commands *cli, stdout, stderr io.Writer) int {
	commands.result = 0
	parser := kong.Must(commands,
		kong.Name("wat"),
		kong.Description(rootDescription),
		kong.Writers(stdout, stderr),
	)
	parsed, err := parser.Parse(args)
	if err != nil {
		// Not FatalIfErrorf: Kong exits with 80 on a parse error.
		parser.Errorf("%v", err)
		return corecli.ExitFailure
	}
	// Doctor reports configuration errors itself, and version needs no project.
	node := parsed.Selected()
	if commands.loadErr != nil && !node.Tag.Has("noproject") {
		_, _ = fmt.Fprintf(stderr, "wat %s: %v\n", node.Name, commands.loadErr)
		return corecli.ExitFailure
	}
	if err := parsed.Run(); err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return corecli.ExitFailure
	}
	return commands.result
}

func initAgents() *common.Registry {
	var agents common.Registry
	claude.Register(&agents)
	copilot.Register(&agents)
	cursor.Register(&agents)
	portableclaude.Register(&agents)
	portablecopilot.Register(&agents)
	portablecursor.Register(&agents)
	return &agents
}

func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

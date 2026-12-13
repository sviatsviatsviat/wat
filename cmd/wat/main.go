package main

import (
	"errors"
	"io"
	"os"
	"os/exec"

	"github.com/alecthomas/kong"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/checkcmd"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/doctorcmd"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hookcmd"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/initcmd"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/installcmd"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/versioncmd"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

func main() {
	agents := initAgents()
	found := shared.OpenProject(os.Getwd, initModules)
	commands := newCLI(agents, found, os.Stdout, os.Stderr)
	os.Exit(run(os.Args[1:], commands, os.Stdout, os.Stderr))
}

const rootDescription = `wat — repository checks and agent hooks for Claude Code, GitHub Copilot and Cursor.

Commands read .wat.json in the current directory, which configures the checks and hooks of every module; without it every module runs with its defaults. Run them in the repository root.

Exit codes:

	0  success, or a wat check with no findings
	1  invalid usage, a hook runtime or protocol error, a wat hook
	   that cannot load .wat.json, or a wat check with findings
	2  a wat hook --fail-closed failure for Claude Code or Cursor,
	   or a host denial that uses exit 2
	3  runtime failure: failed install, missing version
	   build info, invalid .wat.json configuration, or a wat check
	   whose check returned an error
	4  at least one wat doctor check failed`

type cli struct {
	Init    initcmd.Cmd    `cmd:"" help:"create or update .wat.json with every module's effective settings"`
	Install installcmd.Cmd `cmd:"" help:"install the enabled modules' hooks into agent configs"`
	Hook    hookcmd.Cmd    `cmd:"" help:"run the enabled modules' hooks for one agent event"`
	Check   checkcmd.Cmd   `cmd:"" help:"run the checks enabled in .wat.json"`
	Doctor  doctorcmd.Cmd  `cmd:"" help:"verify the .wat.json project and the installed hook entries"`
	Version versioncmd.Cmd `cmd:"" help:"print the wat module / CLI version"`
}

func run(args []string, commands *cli, stdout, stderr io.Writer) int {
	parser := kong.Must(commands,
		kong.Name("wat"),
		kong.Description(rootDescription),
		kong.Writers(stdout, stderr),
	)
	parsed, err := parser.Parse(args)
	if err != nil {
		// Not FatalIfErrorf: Kong exits with 80 on a parse error.
		parser.Errorf("%v", err)
		return shared.ExitUsage
	}
	err = parsed.Run()
	var code shared.Status
	switch {
	case errors.As(err, &code):
		return int(code)
	case err != nil:
		parser.Errorf("%v", err)
		return shared.ExitRuntimeFailure
	}
	return 0
}

func newCLI(agents *common.Registry, found shared.Project, stdout, stderr io.Writer) *cli {
	return &cli{
		Init: initcmd.New(initcmd.Deps{
			Project:   found,
			Stdout:    stdout,
			Stderr:    stderr,
			Stat:      os.Stat,
			WriteFile: os.WriteFile,
		}),
		Install: installcmd.New(installcmd.Deps{
			Agents:    agents,
			Project:   found,
			Stderr:    stderr,
			Stat:      os.Stat,
			ReadFile:  os.ReadFile,
			MkdirAll:  os.MkdirAll,
			WriteFile: os.WriteFile,
			LookPath:  exec.LookPath,
		}),
		Hook: hookcmd.New(hookcmd.Deps{
			Agents:     agents,
			Root:       found.Root,
			Hooks:      found.Hooks,
			ProjectErr: found.Err,
			Stdin:      os.Stdin,
			Stdout:     stdout,
			Stderr:     stderr,
		}),
		Check: checkcmd.New(checkcmd.Deps{
			Root:       found.Root,
			Checks:     found.Checks,
			ProjectErr: found.Err,
			Stdout:     stdout,
			Stderr:     stderr,
		}),
		Doctor: doctorcmd.New(doctorcmd.Deps{
			Doctors:    agents.Doctors(),
			Project:    found,
			Stdout:     stdout,
			Getenv:     os.Getenv,
			LookupEnv:  os.LookupEnv,
			Stat:       os.Stat,
			ReadFile:   os.ReadFile,
			LookPath:   exec.LookPath,
			IsTerminal: isTerminal,
		}),
		Version: versioncmd.New(versioncmd.Deps{Stdout: stdout, Stderr: stderr}),
	}
}

func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

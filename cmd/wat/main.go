package main

import (
	"errors"
	"os"

	"github.com/alecthomas/kong"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/checkrun"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/doctor"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hookcmd"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/initproj"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/installcfg"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

func main() {
	found := discover(project.DefaultDeps(), initModules)
	os.Exit(run(os.Args[1:], newCLI(found, initModules)))
}

const rootDescription = `wat — repository checks and agent hooks for Claude Code, GitHub Copilot and Cursor.

Commands that need a project search upward from the current directory for a .wat.json file, which configures the checks and hooks of every module. WAT_PROJECT_DIR names the directory that contains .wat.json and skips the search.

Exit codes:

	0  success, or a wat check with no findings
	1  invalid usage, a hook runtime or protocol error, a wat hook
	   that cannot load .wat.json, or a wat check with findings
	2  a wat hook --fail-closed failure for Claude Code or Cursor,
	   or a host denial that uses exit 2
	3  runtime failure: no project, failed install, missing version
	   build info, invalid .wat.json configuration, or a wat check
	   whose check returned an error
	4  at least one wat doctor check failed`

type cli struct {
	Init    initCmd    `cmd:"" help:"create or update .wat.json with every module's effective settings"`
	Install installCmd `cmd:"" help:"install the enabled modules' hooks into agent configs"`
	Hook    hookCmd    `cmd:"" help:"run the enabled modules' hooks for one agent event"`
	Check   checkCmd   `cmd:"" help:"run the checks enabled in .wat.json"`
	Doctor  doctorCmd  `cmd:"" help:"verify the .wat.json project and the installed hook entries"`
	Version versionCmd `cmd:"" help:"print the wat module / CLI version"`
}

func run(args []string, commands *cli) int {
	parser := kong.Must(commands,
		kong.Name("wat"),
		kong.Description(rootDescription),
		kong.Writers(stdout, stderr),
	)
	parsed, err := parser.Parse(args)
	if err != nil {
		// Not FatalIfErrorf: Kong exits with 80 on a parse error.
		parser.Errorf("%v", err)
		return exitUsage
	}
	err = parsed.Run()
	var code exitStatus
	switch {
	case errors.As(err, &code):
		return int(code)
	case err != nil:
		parser.Errorf("%v", err)
		return exitRuntimeFailure
	}
	return exitOK
}

func newCLI(found loaded, build func(settings.Config) *modules.Registry) *cli {
	return &cli{
		Init:    initCmd{deps: initproj.DefaultDeps(), build: build},
		Install: installCmd{deps: installcfg.DefaultDeps(), project: found},
		Hook: hookCmd{deps: hookcmd.Deps{
			Root:       found.root,
			Hooks:      found.hooks,
			ProjectErr: found.err,
			Stdin:      os.Stdin,
			Stdout:     stdout,
			Stderr:     stderr,
		}},
		Check: checkCmd{deps: checkrun.Deps{
			Root:       found.root,
			Checks:     found.checks,
			ProjectErr: found.err,
			Stdout:     stdout,
			Stderr:     stderr,
		}},
		Doctor: doctorCmd{deps: doctor.DefaultDeps(), project: found},
	}
}

func discover(location project.Deps, build func(settings.Config) *modules.Registry) loaded {
	root, err := project.ResolveRoot(location)
	if err != nil {
		return loaded{err: err}
	}
	return loadProject(root, build)
}

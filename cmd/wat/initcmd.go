package main

import (
	"fmt"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/initproj"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

type initCmd struct {
	deps  initproj.Deps
	files setting.Templates
	Path  string `arg:"" optional:"" default:"." help:"directory that gets .wat/"`
}

func (c initCmd) Run() error {
	if err := initproj.Init(c.Path, c.files, c.deps, stdout); err != nil {
		_, _ = fmt.Fprintf(stderr, "wat init: %v\n", err)
		return exitStatus(exitRuntimeFailure)
	}
	return nil
}

// initHelp is what "wat init --help" prints below the summary.
const initHelp = `Create the .wat/ directory under the optional path (default: current working directory) and, for
every module compiled into wat, a .wat/<module>.toml that enables all of the module's checks and
hooks, each with its summary as a comment, and sets the options of each check and the settings of the
module's hooks at their defaults. A file's presence enables its module; edit it to turn checks and
hooks off, or delete it to disable the module.

Each path is reported on stdout as created or kept. Safe to re-run: existing files are never
overwritten, so new modules get their file and your edits stay.`

func (initCmd) Help() string { return initHelp }

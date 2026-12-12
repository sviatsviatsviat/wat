package main

import (
	"fmt"
	"io"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/exitstatus"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/initproj"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

type initCmd struct {
	deps   initproj.Deps
	build  func(settings.Config) *modules.Registry
	stdout io.Writer
	stderr io.Writer
}

func (c initCmd) Run() error {
	project := loadProject(".", c.build)
	if project.err != nil {
		_, _ = fmt.Fprintf(c.stderr, "wat init: %v\n", project.err)
		return exitstatus.Status(exitRuntimeFailure)
	}
	content, err := project.config.encode()
	if err == nil {
		err = initproj.Init(content, c.deps, c.stdout)
	}
	if err != nil {
		_, _ = fmt.Fprintf(c.stderr, "wat init: %v\n", err)
		return exitstatus.Status(exitRuntimeFailure)
	}
	return nil
}

const initHelp = `Write .wat.json in the current directory with the effective
settings of every module compiled into wat: every module's "enabled" key, each of its checks with its
"enabled" key and options, and the settings its hooks share, each at its default or, when the file
already exists, at the value the file sets.

A new file holds the defaults. An existing file is rewritten with its values kept and the modules,
checks and options it lacks added at their defaults; its formatting is replaced. An invalid file is reported and left untouched, with exit code 3.

Prints "created .wat.json" or "updated .wat.json" on stdout. Safe to re-run.`

func (initCmd) Help() string { return initHelp }

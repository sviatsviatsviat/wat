package main

import (
	"context"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/checkrun"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
)

// watCheckDepsFn builds the dependencies of wat check. Tests replace it to
// supply their own project root and modules.
var watCheckDepsFn = func() checkrun.Deps {
	return checkrun.Deps{
		Project: project.DefaultDeps(),
		Config:  config.DefaultDeps(),
		Modules: compiledModules(),
		Stdout:  stdout,
		Stderr:  stderr,
	}
}

type checkCmd struct {
	Selectors []string `arg:"" optional:"" name:"module | module/check" help:"what to run; every enabled check when absent"`
}

func newCheckCmd() command { return &checkCmd{} }

func (c checkCmd) run() int {
	return checkrun.Run(context.Background(), c.Selectors, watCheckDepsFn())
}

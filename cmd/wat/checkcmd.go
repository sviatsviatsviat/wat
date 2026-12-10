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

func (c checkCmd) Run() error {
	return status(checkrun.Run(context.Background(), c.Selectors, watCheckDepsFn()))
}

// checkHelp is what "wat check --help" prints below the summary.
const checkHelp = `Run the checks that the repository's .wat/<module>.toml files enable, the same way in CI and locally.

With no arguments every enabled check runs. "module" runs the enabled checks of one module and
"module/check" runs one check; naming a module or check that is unknown or not enabled is a usage
error and nothing runs. Checks run in module order, then check order, whatever the argument order.

Each finding is printed to stdout as "module/check: where: message". A check that could not do
its work prints "module/check: could not check: <error>" to stderr, and the remaining checks still
run. A check missing from a module's file is disabled; a file's presence enables its module. A
check's [checks.<name>] table also holds the options the check declares, and an unknown key or an
invalid value is a configuration error.

wat check needs only the .wat/ directory.

Exit codes: 0 no findings, 1 findings or invalid usage, 3 a check could not run, or no .wat/
directory or invalid configuration.`

func (checkCmd) Help() string { return checkHelp }

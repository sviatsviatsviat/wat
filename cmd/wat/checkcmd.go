package main

import (
	"context"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/checkrun"
)

type checkCmd struct {
	loader    loader
	deps      checkrun.Deps
	Selectors []string `arg:"" optional:"" name:"module | module/check" help:"what to run; every enabled check when absent"`
}

func (c checkCmd) Run() error {
	project, err := c.loader.discover()
	c.deps.Root, c.deps.Checks, c.deps.ProjectErr = project.root, project.checks, err
	return status(checkrun.Run(context.Background(), c.Selectors, c.deps))
}

// checkHelp is what "wat check --help" prints below the summary.
const checkHelp = `Run the checks that the repository's .wat.json enables, the same way in CI and locally.

With no arguments every enabled check runs. "module" runs the enabled checks of one module and
"module/check" runs one check; naming an unknown module or check, or a check that is not enabled, is
a usage error and nothing runs. Checks run in module order, then check order, whatever the argument order.

Each finding is printed to stdout as "module/check: where: message". A check that could not do
its work prints "module/check: could not check: <error>" to stderr, and the remaining checks still
run. A check runs when its module and the check are both enabled: a module's "enabled" key
defaults to the module's own default, and a check's to true. A check's object also holds the
options the check declares, and an unknown key or an invalid value is a configuration error.

wat check needs only .wat.json.

Exit codes: 0 no findings, 1 findings or invalid usage, 3 a check could not run, or no .wat.json
or invalid configuration.`

func (checkCmd) Help() string { return checkHelp }

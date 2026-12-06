package main

import (
	"context"
	"flag"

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

func newCheckCmd() *subcommandRunner {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	return &subcommandRunner{
		name:    "check",
		summary: "run the checks enabled in .wat/",
		usage:   "[module | module/check ...]",
		long: "Run the checks that the repository's .wat/<module>.toml files enable, the same way in CI and locally.\n\n" +
			"With no arguments every enabled check runs. \"module\" runs the enabled checks of one module and\n" +
			"\"module/check\" runs one check; naming a module or check that is unknown or not enabled is a usage\n" +
			"error and nothing runs. Checks run in module order, then check order, whatever the argument order.\n\n" +
			"Each finding is printed to stdout as \"module/check: where: message\". A check that could not do\n" +
			"its work prints \"module/check: could not check: <error>\" to stderr, and the remaining checks still\n" +
			"run. A check missing from a module's file is disabled; a file's presence enables its module. A\n" +
			"check's [checks.<name>] table also holds the options the check declares, and an unknown key or an\n" +
			"invalid value is a configuration error.\n\n" +
			"wat check needs only the .wat/ directory.\n\n" +
			"Exit codes: 0 no findings, 1 findings or invalid usage, 3 a check could not run, or no .wat/\n" +
			"directory or invalid configuration.",
		fs: fs,
		run: func() int {
			return checkrun.Run(context.Background(), fs.Args(), watCheckDepsFn())
		},
	}
}

package main

import (
	"flag"
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/modules"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/initproj"
)

// initDeps holds the dependencies of wat init. Tests replace watInitDepsFn to
// supply their own modules and file system.
type initDeps struct {
	initproj.Deps
	// Modules is every module wat knows; init writes a file for each.
	Modules []modules.Module
}

var watInitDepsFn = func() initDeps {
	return initDeps{Deps: initproj.DefaultDeps(), Modules: compiledModules()}
}

func newInitCmd() *subcommandRunner {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	return &subcommandRunner{
		name:    "init",
		summary: "create .wat/ with a config file for every module",
		usage:   "[path]",
		long: "Create the .wat/ directory under the optional path (default: current working directory) and, for\n" +
			"every module compiled into wat, a .wat/<module>.toml that enables all of the module's checks and\n" +
			"hooks, each with its summary as a comment, and sets the options of each check and the settings of the\n" +
			"module's hooks at their defaults. A\n" +
			"file's presence enables its module; edit it to turn checks and hooks off, or delete it to disable\n" +
			"the module.\n\n" +
			"Each path is reported on stdout as created or kept. Safe to re-run: existing files are never\n" +
			"overwritten, so new modules get their file and your edits stay.",
		fs: fs,
		run: func() int {
			args := fs.Args()
			if len(args) > 1 {
				_, _ = fmt.Fprintln(stderr, "wat init: expected at most one optional path argument")
				return exitUsage
			}
			root := "."
			if len(args) == 1 {
				root = args[0]
			}
			deps := watInitDepsFn()
			if err := initproj.Init(root, deps.Modules, deps.Deps, stdout); err != nil {
				_, _ = fmt.Fprintf(stderr, "wat init: %v\n", err)
				return exitRuntimeFailure
			}
			return exitOK
		},
	}
}

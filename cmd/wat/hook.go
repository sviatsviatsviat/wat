package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/dialect"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hookcmd"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
	"github.com/sviatsviatsviat/wat/internal/modules"
)

// watHookDepsFn builds the dependencies of wat hook. Tests replace it to
// supply their own project root, modules and streams.
var watHookDepsFn = func() hookcmd.Deps {
	return hookcmd.Deps{
		Project: project.DefaultDeps(),
		Config:  config.DefaultDeps(),
		Modules: modules.All(),
		Stdin:   os.Stdin,
		Stdout:  stdout,
		Stderr:  stderr,
	}
}

func newHookCmd() *subcommandRunner {
	fs := flag.NewFlagSet("hook", flag.ContinueOnError)
	shared := &sharedFlags{}
	addAgentFlag(fs, shared)
	addEventFlag(fs, shared)
	addFailClosedFlag(fs, shared)
	return &subcommandRunner{
		name:    "hook",
		summary: "run the enabled modules' hooks for one agent event",
		long: "Run the hooks of the modules that the repository's .wat/<module>.toml files enable, for one native\n" +
			"event that an agent reports, reading the event payload from stdin.\n\n" +
			"Installed commands pass --agent and --event, and both are required. wat reads the payload once,\n" +
			"runs every hook that handles the event in module order, merges their responses, writes one\n" +
			"response to stdout and exits with the agent's code. An event that no enabled hook handles writes\n" +
			"no response, warns on stderr and exits 0. A payload that names a different agent or event only warns on stderr.\n\n" +
			"A hook, decode, merge or encode error exits 1, which Claude Code and Cursor treat as fail-open, and\n" +
			"so does a missing .wat/ directory or invalid configuration. With --fail-closed these failures exit\n" +
			"with the agent's deny code instead: 2 for Claude Code and Cursor. Copilot blocks on exit 1 and\n" +
			"treats exit 2 as a warning, so for Copilot the flag changes nothing. The codes of a successful run\n" +
			"are unchanged.",
		fs:     fs,
		shared: shared,
		run: func() int {
			if fs.NArg() > 0 {
				_, _ = fmt.Fprintln(stderr, "wat hook: unexpected positional arguments")
				return exitUsage
			}
			agent := dialect.Parse(shared.agentValue())
			event := strings.TrimSpace(shared.eventValue())
			if agent == "" || event == "" {
				_, _ = fmt.Fprintln(stderr, "wat hook: --agent and --event are required")
				return exitUsage
			}
			return hookcmd.Run(context.Background(), hookcmd.Config{
				Agent:      agent,
				Event:      event,
				FailClosed: shared.failClosedValue(),
			}, watHookDepsFn())
		},
	}
}

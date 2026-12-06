package main

import (
	"flag"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hookrun"
)

func newRunCmd() *subcommandRunner {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	shared := &sharedFlags{}
	addAgentFlag(fs, shared)
	addEventFlag(fs, shared)
	addFailClosedFlag(fs, shared)
	return &subcommandRunner{
		name:    "run",
		summary: "execute .wat/hooks.go on hook invocation",
		long: "Build (if needed) and execute the user's hook script, passing stdin through untouched.\n\n" +
			"wat run hashes the .wat/ sources (except .cache/ and testdata/), wat and Go versions, target, and build\n" +
			"settings to compute a cache key, then executes a cached binary under .wat/.cache/ on subsequent invocations.\n\n" +
			"Installed commands pass --agent and --event; wat forwards them to the hooks binary so Serve can\n" +
			"skip dialect detection and hook_event_name peek. Payload disagreements warn on stderr.\n\n" +
			"A build failure exits 1, which agents treat as fail-open; with --fail-closed it exits 2 so\n" +
			"permission-gating agents deny the operation.",
		run: func() int {
			cfg := hookrun.Config{
				Agent:      shared.agentValue(),
				Event:      shared.eventValue(),
				FailClosed: shared.failClosedValue(),
			}
			return hookrun.Run(cfg, watModuleVersionFn(), hookrun.DefaultDeps(), stderr)
		},
		fs:     fs,
		shared: shared,
	}
}

package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hooktest"
)

func newTestCmd() *subcommandRunner {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	shared := &sharedFlags{}
	addAgentFlag(fs, shared)
	addEventFlag(fs, shared)
	fixture := fs.String("fixture", "", "path to fixture JSON, or \"-\" for stdin")
	expect := fs.String("expect", "", "path to expect JSON (default: <fixture>.expect.json when present)")
	verbose := fs.Bool("verbose", false, "print hook stderr")
	return &subcommandRunner{
		name:    "test",
		summary: "run hook script against fixture payloads",
		long: "Run the user's hook script against a fixture payload without invoking an agent.\n\n" +
			"wat test builds and executes the same cached .wat/hooks binary as wat run, feeding the\n" +
			"fixture on stdin. Pass --agent, register the fixture's native event, and wat test prints\n" +
			"fixture agent/event, the hook's stdout JSON, and exit code so you can iterate on handlers\n" +
			"locally. Optional --event is forwarded as a dispatch hint (same as wat run).\n\n" +
			"When <fixture>.expect.json exists (or --expect is set), wat test also asserts exit code,\n" +
			"decision, and stdout substrings from that document. A matching expect run exits 0; a\n" +
			"mismatch exits 1. Without an expect document, the command returns the hook exit code.\n\n" +
			"An expect document is a JSON object with any of these fields; unknown fields are rejected:\n\n" +
			"\texit             exact hook process exit code\n" +
			"\tdecision         recognized decision from hook stdout, such as deny or allow\n" +
			"\tstdout_contains  substrings hook stdout must contain\n" +
			"\tstdout_empty     whether hook stdout, trimmed, must be empty",
		fs:     fs,
		shared: shared,
		run: func() int {
			if fs.NArg() > 0 {
				_, _ = fmt.Fprintln(stderr, "wat test: unexpected positional arguments")
				return exitUsage
			}
			if strings.TrimSpace(*fixture) == "" {
				_, _ = fmt.Fprintln(stderr, "wat test: --fixture is required")
				return exitUsage
			}

			cfg := hooktest.Config{
				Agent:   shared.agentValue(),
				Event:   shared.eventValue(),
				Fixture: *fixture,
				Expect:  *expect,
				Verbose: *verbose,
			}
			return hooktest.Run(cfg, watModuleVersionFn(), hooktest.DefaultDeps(stdout), os.Stdin, stderr)
		},
	}
}

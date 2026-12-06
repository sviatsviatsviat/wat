package main

import (
	"flag"
	"fmt"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/installcfg"
)

func newInstallCmd() *subcommandRunner {
	fs := flag.NewFlagSet("install", flag.ContinueOnError)
	agent := fs.String("agent", "all", "agent dialect to install for (claude, copilot, cursor, all)")
	watPath := fs.String("wat-path", "", "path to wat executable (defaults to resolving wat from PATH)")
	return &subcommandRunner{
		name:    "install",
		summary: "install registered hooks into agent configs",
		long: "Build the .wat/ hook project, inspect its exported Hooks registrations, and reconcile hook configuration\n" +
			"entries for Claude Code (.claude/settings.json), GitHub Copilot (.github/hooks/wat.json), and Cursor\n" +
			"(.cursor/hooks.json).\n\n" +
			"Only registered native events are installed, one command per event however many handlers it has.\n" +
			"Stale wat-managed entries are removed; other entries and fields are preserved. Re-run after changing\n" +
			"which events are registered; handler code changes need no reinstall, because wat run rebuilds when\n" +
			"sources change.\n\n" +
			"Each command names wat by absolute path, from --wat-path or resolved from PATH. A path with whitespace\n" +
			"or shell metacharacters is double-quoted and escaped.",
		fs: fs,
		run: func() int {
			plan, err := installcfg.ParseAgentPlan(*agent)
			if err != nil {
				_, _ = fmt.Fprintf(stderr, "wat install: %v\n", err)
				return exitUsage
			}
			if err := installcfg.Install(installcfg.Config{
				Agents:     plan,
				WatPath:    *watPath,
				WatVersion: watModuleVersionFn(),
			}, installcfg.DefaultDeps()); err != nil {
				_, _ = fmt.Fprintf(stderr, "wat install: %v\n", err)
				return exitRuntimeFailure
			}
			return exitOK
		},
	}
}

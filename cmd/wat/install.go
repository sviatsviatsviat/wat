package main

import (
	"flag"
	"fmt"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/installcfg"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/modules"
)

// installDeps holds the dependencies of wat install. Tests replace
// watInstallDepsFn to supply their own modules and file system.
type installDeps struct {
	installcfg.Deps
	// Modules is every module wat knows; install registers the events of the
	// hooks of those the repository enables.
	Modules []module.Module
}

var watInstallDepsFn = func() installDeps {
	return installDeps{Deps: installcfg.DefaultDeps(), Modules: modules.All()}
}

func newInstallCmd() *subcommandRunner {
	fs := flag.NewFlagSet("install", flag.ContinueOnError)
	agent := fs.String("agent", "all", "agent dialect to install for (claude, copilot, cursor, all)")
	watPath := fs.String("wat-path", "", "path to wat executable (defaults to resolving wat from PATH)")
	return &subcommandRunner{
		name:    "install",
		summary: "install the enabled modules' hooks into agent configs",
		long: "Reconcile hook configuration entries for Claude Code (.claude/settings.json), GitHub Copilot\n" +
			"(.github/hooks/wat.json), and Cursor (.cursor/hooks.json) with the hooks of the modules that the\n" +
			"repository's .wat/<module>.toml files enable.\n\n" +
			"Only native events that an enabled module handles are installed, one \"wat hook --agent A --event E\"\n" +
			"command per event however many hooks handle it. Stale wat-managed entries, including the \"wat run\"\n" +
			"entries an older wat wrote, are removed or replaced; other entries and fields are preserved. Re-run\n" +
			"after enabling or disabling a module or upgrading wat to a version that handles more events.\n\n" +
			"Each command names wat by absolute path, from --wat-path or resolved from PATH. A path with whitespace\n" +
			"or shell metacharacters is double-quoted and escaped.",
		fs: fs,
		run: func() int {
			plan, err := installcfg.ParseAgentPlan(*agent)
			if err != nil {
				_, _ = fmt.Fprintf(stderr, "wat install: %v\n", err)
				return exitUsage
			}
			deps := watInstallDepsFn()
			if err := installcfg.Install(installcfg.Config{
				Agents:  plan,
				WatPath: *watPath,
				Modules: deps.Modules,
			}, deps.Deps); err != nil {
				_, _ = fmt.Fprintf(stderr, "wat install: %v\n", err)
				return exitRuntimeFailure
			}
			return exitOK
		},
	}
}

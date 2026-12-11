package main

import (
	"fmt"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/installcfg"
)

type installCmd struct {
	loader  loader
	deps    installcfg.Deps
	Agent   string `default:"all" help:"agent dialect to install for (claude, copilot, cursor, all)"`
	WatPath string `help:"path to wat executable (defaults to resolving wat from PATH)"`
}

func (c installCmd) Run() error {
	plan, err := installcfg.ParseAgentPlan(c.Agent)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "wat install: %v\n", err)
		return exitStatus(exitUsage)
	}
	project, err := c.loader.discover()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "wat install: %v\n", err)
		return exitStatus(exitRuntimeFailure)
	}
	config := installcfg.Config{Root: project.root, Hooks: project.hooks, Agents: plan, WatPath: c.WatPath}
	if err := installcfg.Install(config, c.deps); err != nil {
		_, _ = fmt.Fprintf(stderr, "wat install: %v\n", err)
		return exitStatus(exitRuntimeFailure)
	}
	return nil
}

// installHelp is what "wat install --help" prints below the summary.
const installHelp = `Reconcile hook configuration entries for Claude Code (.claude/settings.json), GitHub Copilot
(.github/hooks/wat.json), and Cursor (.cursor/hooks.json) with the hooks of the modules that the
repository's .wat.json enables.

Only native events that an enabled module handles are installed, one "wat hook --agent A --event E"
command per event however many hooks handle it. Stale wat-managed entries are removed or
replaced; other entries and fields are preserved. Re-run
after enabling or disabling a module or upgrading wat to a version that handles more events.

Each command names wat by absolute path, from --wat-path or resolved from PATH. A path with whitespace
or shell metacharacters is double-quoted and escaped.`

func (installCmd) Help() string { return installHelp }

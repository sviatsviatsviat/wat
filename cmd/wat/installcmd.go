package main

import (
	"fmt"
	"io"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/exitstatus"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/installcfg"
)

type installCmd struct {
	deps    installcfg.Deps
	project loaded
	stderr  io.Writer
	Agent   string `default:"all" help:"agent dialect to install for (claude, copilot, cursor, all)"`
	WatPath string `help:"path to wat executable (defaults to resolving wat from PATH)"`
}

func (c installCmd) Run() error {
	plan, err := installcfg.ParseAgentPlan(c.Agent)
	if err != nil {
		_, _ = fmt.Fprintf(c.stderr, "wat install: %v\n", err)
		return exitstatus.Status(exitUsage)
	}
	if c.project.err != nil {
		_, _ = fmt.Fprintf(c.stderr, "wat install: %v\n", c.project.err)
		return exitstatus.Status(exitRuntimeFailure)
	}
	cfg := installcfg.Config{Root: c.project.root, Hooks: c.project.hooks, Agents: plan, WatPath: c.WatPath}
	if err := installcfg.Install(cfg, c.deps); err != nil {
		_, _ = fmt.Fprintf(c.stderr, "wat install: %v\n", err)
		return exitstatus.Status(exitRuntimeFailure)
	}
	return nil
}

const installHelp = `Reconcile hook configuration entries for Claude Code (.claude/settings.json), GitHub Copilot
(.github/hooks/wat.json), and Cursor (.cursor/hooks.json) with the hooks of the modules that the
repository's .wat.json enables. Without .wat.json every module runs with its defaults.

Only native events that an enabled module handles are installed, one "wat hook --agent A --event E"
command per event however many hooks handle it. Stale wat-managed entries are removed or
replaced; other entries and fields are preserved. Re-run
after enabling or disabling a module or upgrading wat to a version that handles more events.

wat reads .wat.json only from its working directory, so a Claude Code command first runs
cd "$CLAUDE_PROJECT_DIR" and a Copilot entry sets "cwd" to "."; Cursor runs project hooks in the
project root already.

Each command names wat by absolute path, from --wat-path or resolved from PATH. A path with whitespace
or shell metacharacters is double-quoted and escaped.`

func (installCmd) Help() string { return installHelp }

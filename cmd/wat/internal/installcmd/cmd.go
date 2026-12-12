package installcmd

import (
	"fmt"
	"io"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
)

// Cmd is the wat install command, whose flags Kong parses into it. New builds
// one.
type Cmd struct {
	deps    Deps
	project shared.Project
	stderr  io.Writer
	Agent   string `default:"all" help:"agent dialect to install for (claude, copilot, cursor, all)"`
	WatPath string `help:"path to wat executable (defaults to resolving wat from PATH)"`
}

// New returns the command that installs the hooks of project, and reports
// errors to stderr.
func New(deps Deps, project shared.Project, stderr io.Writer) Cmd {
	return Cmd{deps: deps, project: project, stderr: stderr}
}

// Run writes the hook entries. It returns nil, or a shared.Status: 1 for an
// unknown agent, 3 for errors.
func (c Cmd) Run() error {
	plan, err := parseAgentPlan(c.Agent)
	if err != nil {
		_, _ = fmt.Fprintf(c.stderr, "wat install: %v\n", err)
		return shared.Status(shared.ExitUsage)
	}
	if c.project.Err != nil {
		_, _ = fmt.Fprintf(c.stderr, "wat install: %v\n", c.project.Err)
		return shared.Status(shared.ExitRuntimeFailure)
	}
	cfg := config{Root: c.project.Root, Hooks: c.project.Hooks, Agents: plan, WatPath: c.WatPath}
	if err := install(cfg, c.deps); err != nil {
		_, _ = fmt.Fprintf(c.stderr, "wat install: %v\n", err)
		return shared.Status(shared.ExitRuntimeFailure)
	}
	return nil
}

const help = `Reconcile hook configuration entries for Claude Code (.claude/settings.json), GitHub Copilot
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

// Help returns the long help of wat install, which Kong prints.
func (Cmd) Help() string { return help }

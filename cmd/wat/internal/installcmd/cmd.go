package installcmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/core/install"
)

// Cmd is the wat install command, whose flags Kong parses into it. New builds
// one.
type Cmd struct {
	Deps    `kong:"-"`
	Agent   string `default:"all" help:"agent dialect to install for (claude, copilot, cursor, all)"`
	WatPath string `help:"path to wat executable (defaults to wat on PATH when it is the running wat, else the running wat's path)"`
}

// New returns the command that installs the hooks of deps.
func New(deps Deps) Cmd {
	return Cmd{Deps: deps}
}

// Run writes the hook entries for the selected agent or agents.
func (c Cmd) Run() error {
	name := strings.TrimSpace(strings.ToLower(c.Agent))
	if name == "all" {
		name = ""
	}
	installers, ok := c.GetInstallers(name)
	if !ok {
		return fmt.Errorf("wat install: unknown agent %q", c.Agent)
	}
	if err := c.install(installers); err != nil {
		return fmt.Errorf("wat install: %w", err)
	}
	return nil
}

const help = `Reconcile hook configuration entries for Claude Code (.claude/settings.json), GitHub Copilot
(.github/hooks/wat.json), and Cursor (.cursor/hooks.json) with the hooks of the modules that the
repository's .wat.json enables. Without .wat.json every module runs with its defaults.

Only native events that an enabled module handles are installed, one "wat hook --agent A --event E"
command per event however many hooks handle it. No module of this release handles an event of these
agents, so the command removes the entries that releases up to v0.10.0 wrote. Stale wat-managed entries are removed or
replaced; other entries and fields are preserved. Re-run
after enabling or disabling a module or upgrading wat to a version that handles more events.

wat reads .wat.json only from its working directory, so a Claude Code command first runs
cd "$CLAUDE_PROJECT_DIR" and a Copilot entry sets "cwd" to "."; Cursor runs project hooks in the
project root already.

Each command names wat by the absolute path of --wat-path when it is given; otherwise as the bare
name wat when the wat on PATH is the wat running this command, and otherwise by the running wat's
absolute path. A path is double-quoted, with shell metacharacters escaped.`

// Help returns the long help of wat install, which Kong prints.
func (Cmd) Help() string { return help }

func (c Cmd) install(installers []install.Installer) error {
	watPath, err := resolveWatPath(c.WatPath, c.Deps)
	if err != nil {
		return err
	}

	in := install.Call{
		Root:             c.Root,
		WatPath:          watPath,
		GetHooks:         c.GetHooks,
		ParseHookCommand: c.ParseHookCommand,
		ReadFile:         c.ReadFile,
		Stat:             c.Stat,
		MkdirAll:         c.MkdirAll,
		WriteFile:        c.WriteFile,
	}
	for _, installer := range installers {
		if err := installer(in); err != nil {
			return err
		}
	}
	return nil
}

func resolveWatPath(flagValue string, deps Deps) (string, error) {
	if strings.TrimSpace(flagValue) != "" {
		abs, err := filepath.Abs(flagValue)
		if err == nil {
			return abs, nil
		}
		return flagValue, nil
	}
	p, err := deps.Executable()
	if err != nil {
		return "", fmt.Errorf("resolve wat executable: %w", err)
	}
	if onPath, err := deps.LookPath("wat"); err == nil && sameFile(deps.Stat, onPath, p) {
		return "wat", nil
	}
	abs, err := filepath.Abs(p)
	if err == nil {
		return abs, nil
	}
	return p, nil
}

func sameFile(stat func(string) (os.FileInfo, error), a, b string) bool {
	infoA, errA := stat(a)
	infoB, errB := stat(b)
	return errA == nil && errB == nil && os.SameFile(infoA, infoB)
}

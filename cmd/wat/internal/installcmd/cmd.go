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
	Agent   string `default:"all" help:"agent dialect to clean up (claude, copilot, cursor, all)"`
	WatPath string `help:"path to wat executable (defaults to wat on PATH when it is the running wat, else the running wat's path)"`
}

// New returns the command that removes the old wat hook entries, as deps tells.
func New(deps Deps) Cmd {
	return Cmd{Deps: deps}
}

// Run removes the old wat hook entries from the config of the selected agent or
// agents.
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

const help = `Remove the hook entries that releases up to v0.10.0 of wat wrote into the configuration of Claude
Code (.claude/settings.json), GitHub Copilot (.github/hooks/wat.json), and Cursor
(.cursor/hooks.json). wat installs no hook of its own now, so the command only cleans up. Other
entries and fields are preserved, and a missing file is not created.

An entry is removed when its command is "wat hook --agent A --event E" for the agent of its file and
its program is the wat that --wat-path names, or any program named wat. Without --wat-path that wat is
the one on PATH when it is the running wat, and otherwise the running wat.`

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
		ParseHookCommand: c.ParseHookCommand,
		ReadFile:         c.ReadFile,
		Stat:             c.Stat,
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

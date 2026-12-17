package common

import (
	"path/filepath"
	"strings"
)

const hookSubcommand = "hook"

// HookCommand is an installed command that runs wat hook, as the wat hook flags
// of its command line name it.
type HookCommand struct {
	// Program is the executable path of the command, with its shell quoting removed.
	Program string
	// Agent is the --agent value.
	Agent string
	// Event is the --event value.
	Event string
}

func (c HookCommand) isWat(watAbs string) bool {
	if c.Program == strings.TrimSpace(watAbs) {
		return true
	}
	base := strings.ReplaceAll(c.Program, "\\", "/")
	return strings.TrimSuffix(strings.ToLower(filepath.Base(base)), ".exe") == "wat"
}

func (c HookCommand) managedFor(agent, watAbs string) bool {
	// Any other command, however it mentions wat, is foreign and left untouched.
	return c.Agent == agent && c.isWat(watAbs)
}

package claude

import (
	"github.com/sviatsviatsviat/wat/internal/core/composition"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

const dialect = "claude"

// Register adds Claude Code to r, the Registry that the composition root takes
// every agent from.
func Register(r *composition.Registry) {
	r.Register(dialect, hookConfig(), disabledHooks)
}

func hookConfig() hooks.HookConfig {
	return hooks.HookConfig{Path: ".claude/settings.json", Commands: installedCommands, Reconcile: reconcile}
}

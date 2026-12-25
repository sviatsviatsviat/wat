package copilot

import (
	"github.com/sviatsviatsviat/wat/internal/agents/common"
	"github.com/sviatsviatsviat/wat/internal/core/composition"
)

const dialect = "copilot"

// Register adds GitHub Copilot to r, the Registry that the composition root takes
// every agent from.
func Register(r *composition.Registry) {
	// Copilot resolves cwd against the repository root, and does not document
	// where a command without one runs:
	// https://docs.github.com/en/copilot/reference/hooks-configuration
	config := common.FlatHookConfig{File: ".github/hooks/wat.json", Cwd: "."}.HookConfig()
	r.Register(dialect, config, nil)
}

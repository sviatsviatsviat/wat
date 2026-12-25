package copilot

import (
	"github.com/sviatsviatsviat/wat/internal/agents/common"
	"github.com/sviatsviatsviat/wat/internal/core/composition"
)

const dialect = "copilot"

// Register adds GitHub Copilot to r, the Registry that the composition root takes
// every agent from.
func Register(r *composition.Registry) {
	config := common.FlatHookConfig{File: ".github/hooks/wat.json"}.HookConfig()
	r.Register(dialect, config)
}

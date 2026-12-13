package copilot

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/portable"
)

// Register adds GitHub Copilot to r, the Registry that the composition root takes
// every agent from.
func Register(r *common.Registry) {
	agent := common.Agent{
		Name:            runtime.Dialect,
		PortableAdapter: portable.Adapter().Adapt,
		// Copilot resolves cwd against the repository root, and does not document
		// where a command without one runs:
		// https://docs.github.com/en/copilot/reference/hooks-configuration
		Config: common.FlatHookConfig{File: ".github/hooks/wat.json", Cwd: "."},
	}
	r.Register(agent, event.FailClosedExit, nil)
}

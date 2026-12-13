package claude

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/portable"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Register adds Claude Code to r, the Registry that the composition root takes
// every agent from.
func Register(r *common.Registry) {
	agent := common.Agent{
		Name:           runtime.Dialect,
		Manifest:       portable.Manifest(),
		FailClosedExit: event.FailClosedExit,
		Config:         hookConfig{},
	}
	r.Add(agent)
	r.AddDoctor(common.Doctor{Agent: agent.Name, Config: agent.Config, Settings: disabledHooks})
}

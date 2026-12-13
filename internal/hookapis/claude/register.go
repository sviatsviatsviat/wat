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
	r.Add(common.Agent{
		Name:           runtime.Dialect,
		Manifest:       portable.Manifest(),
		FailClosedExit: event.FailClosedExit,
		Config:         hookConfig{},
	}.WithDoctor(disabledHooks))
}

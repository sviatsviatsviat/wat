package cursor

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/portable"
)

// Register adds Cursor to r, the Registry that the composition root takes every
// agent from.
func Register(r *common.Registry) {
	agent := common.Agent{
		Name:            runtime.Dialect,
		PortableAdapter: portable.Adapter().Adapt,
		// Cursor runs project hooks from the project root:
		// https://cursor.com/docs/hooks
		Config: common.FlatHookConfig{File: ".cursor/hooks.json"},
	}
	r.Register(agent, event.FailClosedExit, nil)
}

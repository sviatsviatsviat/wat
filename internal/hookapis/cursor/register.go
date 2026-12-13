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
	r.Add(common.Agent{
		Name:           runtime.Dialect,
		Manifest:       portable.Manifest(),
		FailClosedExit: event.FailClosedExit,
		// Cursor runs project hooks from the project root:
		// https://cursor.com/docs/hooks
		Config: common.FlatHookConfig{File: ".cursor/hooks.json"},
	}.WithDoctor(nil))
}

package cursor

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/run"

	sdkcursor "github.com/sviatsviatsviat/wat/internal/agent/cursor"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/model"
)

// RegisterSubagentStart registers fn on the Cursor SubagentStart chain.
func RegisterSubagentStart(fn model.SubagentStartHandler) run.Hooks {
	if fn == nil {
		return nil
	}
	return sdkcursor.UseHooks().SubagentStart(func(ctx context.Context, hook sdkcursor.SubagentStart, _ sdkcursor.SubagentStartResults) (sdkcursor.PermissionOutput, error) {
		return nil, fn(ctx, *MapSubagentStart(hook))
	})
}

// MapSubagentStart returns the portable event for the native SubagentStart event e, never nil.
func MapSubagentStart(e sdkcursor.SubagentStart) *model.SubagentStartEvent {
	return &model.SubagentStartEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Subagent: &model.Subagent{ID: e.SubagentID, Type: e.SubagentType, Task: e.Task},
	}
}

package claude

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/run"

	sdkclaude "github.com/sviatsviatsviat/wat/internal/agent/claude"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/model"
)

// RegisterSubagentStart registers fn on the Claude SubagentStart chain.
func RegisterSubagentStart(fn model.SubagentStartHandler) run.Hooks {
	if fn == nil {
		return nil
	}
	return sdkclaude.UseHooks().SubagentStart(func(ctx context.Context, hook sdkclaude.SubagentStart, _ sdkclaude.SubagentStartResults) (sdkclaude.CommonOutput, error) {
		return nil, fn(ctx, *MapSubagentStart(hook))
	})
}

// MapSubagentStart returns the portable event for the native SubagentStart event e, never nil.
func MapSubagentStart(e sdkclaude.SubagentStart) *model.SubagentStartEvent {
	return &model.SubagentStartEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Subagent: &model.Subagent{ID: e.AgentID, Type: e.AgentType},
	}
}

package copilot

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/run"

	sdkcopilot "github.com/sviatsviatsviat/wat/internal/agent/copilot"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/model"
)

// RegisterSubagentStart registers fn on the Copilot SubagentStart chain.
func RegisterSubagentStart(fn model.SubagentStartHandler) run.Hooks {
	if fn == nil {
		return nil
	}
	return sdkcopilot.UseHooks().SubagentStart(func(ctx context.Context, hook sdkcopilot.SubagentStart, _ sdkcopilot.SubagentStartResults) (sdkcopilot.SubagentStartOutput, error) {
		return nil, fn(ctx, *MapSubagentStart(hook))
	})
}

// MapSubagentStart returns the portable event for the native SubagentStart event e, never nil.
func MapSubagentStart(e sdkcopilot.SubagentStart) *model.SubagentStartEvent {
	return &model.SubagentStartEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Subagent: &model.Subagent{
			Type:    e.Name(),
			Task:    e.DisplayName(),
			Summary: e.AgentDescription,
		},
	}
}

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
		return nil, fn(ctx, *mapSubagentStart(hook))
	})
}

func mapSubagentStart(e sdkcopilot.SubagentStart) *model.SubagentStartEvent {
	return &model.SubagentStartEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Subagent: &model.Subagent{
			Type:    e.Name(),
			Task:    e.DisplayName(),
			Summary: e.AgentDescription,
		},
	}
}

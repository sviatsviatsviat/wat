package portablecopilot

import (
	"github.com/sviatsviatsviat/wat/internal/agents/copilot"
	"github.com/sviatsviatsviat/wat/internal/agents/portable"
)

func mapPostToolUse(e copilot.PostToolUseEvent) *portable.PostToolEvent {
	return &portable.PostToolEvent{
		Envelope: envelope(e.Envelope, copilot.PostToolUse.Target()),
		Tool:     toolCall(e.NativeToolName(), e.Input()),
	}
}

func postToolUseOutput(r *portable.PostToolResult) (*copilot.PostToolUseOutput, error) {
	return copilot.PostToolUse.Output(r.Message), nil
}

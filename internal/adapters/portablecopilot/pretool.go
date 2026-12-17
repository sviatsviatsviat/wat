package portablecopilot

import (
	"github.com/sviatsviatsviat/wat/internal/agents/copilot"
	"github.com/sviatsviatsviat/wat/internal/agents/portable"
)

func mapPreToolUse(e copilot.PreToolUseEvent) *portable.PreToolEvent {
	return &portable.PreToolEvent{
		Envelope: envelope(e.Envelope, copilot.PreToolUse.Target()),
		Tool:     toolCall(e.NativeToolName(), e.Input()),
	}
}

func preToolUseOutput(r *portable.PreToolResult) (*copilot.PreToolUseOutput, error) {
	return copilot.PreToolUse.Output(r.Reason), nil
}

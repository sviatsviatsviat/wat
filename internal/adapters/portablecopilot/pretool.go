package portablecopilot

import (
	"github.com/sviatsviatsviat/wat/internal/agents/copilot"
	"github.com/sviatsviatsviat/wat/internal/agents/portable"
)

func mapPreToolUse(e copilot.PreToolUseEvent) *portable.PreToolEvent {
	return toolEvent[portable.PreToolEvent](e.Envelope, copilot.PreToolUse.Target(), e.ToolFields)
}

func preToolUseOutput(r *portable.PreToolResult) (*copilot.PreToolUseOutput, error) {
	return copilot.PreToolUse.Output(r.Reason), nil
}

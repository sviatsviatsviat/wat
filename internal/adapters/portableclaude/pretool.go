package portableclaude

import (
	"github.com/sviatsviatsviat/wat/internal/agents/claude"
	"github.com/sviatsviatsviat/wat/internal/agents/portable"
)

func mapPreToolUse(e claude.PreToolUseEvent) *portable.PreToolEvent {
	return &portable.PreToolEvent{
		Envelope: envelope(e.Envelope, claude.PreToolUse.Target()),
		Tool:     portable.NewToolCall(e.ToolName, e.ToolInput.Raw(), e.ToolUseID),
	}
}

func preToolUseOutput(r *portable.PreToolResult) (*claude.PreToolUseOutput, error) {
	return claude.PreToolUse.Output(r.Reason), nil
}

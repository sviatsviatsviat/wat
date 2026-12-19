package portableclaude

import (
	"github.com/sviatsviatsviat/wat/internal/agents/claude"
	"github.com/sviatsviatsviat/wat/internal/agents/portable"
)

func mapPostToolUse(e claude.PostToolUseEvent) *portable.PostToolEvent {
	return &portable.PostToolEvent{
		Envelope: envelope(e.Envelope, claude.PostToolUse.Target()),
		Tool:     portable.NewToolCall(e.ToolName, e.ToolInput.Raw(), e.ToolUseID),
	}
}

func postToolUseOutput(r *portable.PostToolResult) (*claude.PostToolUseOutput, error) {
	return claude.PostToolUse.Output(r.Message), nil
}

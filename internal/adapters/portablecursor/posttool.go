package portablecursor

import (
	"github.com/sviatsviatsviat/wat/internal/agents/cursor"
	"github.com/sviatsviatsviat/wat/internal/agents/portable"
)

func mapPostToolUse(e cursor.PostToolUseEvent) *portable.PostToolEvent {
	return &portable.PostToolEvent{
		Envelope: envelope(e.Envelope, cursor.PostToolUse.Target()),
		Tool:     portable.NewToolCall(e.ToolName, e.ToolInput.Raw(), e.ToolUseID),
	}
}

func postToolUseOutput(r *portable.PostToolResult) (*cursor.PostToolUseOutput, error) {
	return cursor.PostToolUse.Output(r.Message), nil
}

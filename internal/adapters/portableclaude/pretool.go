package portableclaude

import (
	"github.com/sviatsviatsviat/wat/internal/agents/claude"
	"github.com/sviatsviatsviat/wat/internal/agents/portable/model"
	portablepretool "github.com/sviatsviatsviat/wat/internal/agents/portable/pretool"
)

func mapPreToolUse(e claude.PreToolUseEvent) *portablepretool.Event {
	return &portablepretool.Event{
		Envelope: envelope(e.Envelope, claude.PreToolUse.Target()),
		Tool:     model.NewToolCall(e.ToolName, e.ToolInput.Raw(), e.ToolUseID),
	}
}

func preToolUseOutput(r *portablepretool.Result) (*claude.PreToolUseOutput, error) {
	return claude.PreToolUse.Output(r.Reason), nil
}

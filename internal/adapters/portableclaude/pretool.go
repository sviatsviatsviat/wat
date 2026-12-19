package portableclaude

import (
	"github.com/sviatsviatsviat/wat/internal/agents/claude"
	"github.com/sviatsviatsviat/wat/internal/agents/portable"
)

func mapPreToolUse(e claude.PreToolUseEvent) *portable.PreToolEvent {
	return toolEvent[portable.PreToolEvent](e.Envelope, claude.PreToolUse.Target(), e.ToolFields)
}

func preToolUseOutput(r *portable.PreToolResult) (*claude.PreToolUseOutput, error) {
	return claude.PreToolUse.Output(r.Reason), nil
}

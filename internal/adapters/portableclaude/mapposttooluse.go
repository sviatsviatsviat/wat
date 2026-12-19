package portableclaude

import (
	"github.com/sviatsviatsviat/wat/internal/adapters/common"
	"github.com/sviatsviatsviat/wat/internal/agents/claude"
	"github.com/sviatsviatsviat/wat/internal/agents/portable"
)

func mapPostToolUse(e claude.PostToolUseEvent) *portable.PostToolEvent {
	return common.PostToolEvent(envelope(e.Envelope, claude.PostToolUse.Target()), portable.NewToolCall(e.ToolName, e.ToolInput.Raw(), e.ToolUseID))
}

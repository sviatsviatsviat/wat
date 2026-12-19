package portablecursor

import (
	"github.com/sviatsviatsviat/wat/internal/adapters/common"
	"github.com/sviatsviatsviat/wat/internal/agents/cursor"
	"github.com/sviatsviatsviat/wat/internal/agents/portable"
)

func mapPostToolUse(e cursor.PostToolUseEvent) *portable.PostToolEvent {
	return common.PostToolEvent(envelope(e.Envelope, cursor.PostToolUse.Target()), portable.NewToolCall(e.ToolName, e.ToolInput.Raw(), e.ToolUseID))
}

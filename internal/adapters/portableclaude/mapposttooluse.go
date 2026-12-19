package portableclaude

import (
	"github.com/sviatsviatsviat/wat/internal/agents/claude"
	"github.com/sviatsviatsviat/wat/internal/agents/portable"
)

func mapPostToolUse(e claude.PostToolUseEvent) *portable.PostToolEvent {
	return toolEvent[portable.PostToolEvent](e.Envelope, claude.PostToolUse.Target(), e.ToolFields)
}

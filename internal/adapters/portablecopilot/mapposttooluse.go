package portablecopilot

import (
	"github.com/sviatsviatsviat/wat/internal/agents/copilot"
	"github.com/sviatsviatsviat/wat/internal/agents/portable"
)

func mapPostToolUse(e copilot.PostToolUseEvent) *portable.PostToolEvent {
	return toolEvent[portable.PostToolEvent](e.Envelope, copilot.PostToolUse.Target(), e.ToolFields)
}

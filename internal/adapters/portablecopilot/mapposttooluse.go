package portablecopilot

import (
	"github.com/sviatsviatsviat/wat/internal/adapters/common"
	"github.com/sviatsviatsviat/wat/internal/agents/copilot"
	"github.com/sviatsviatsviat/wat/internal/agents/portable"
)

func mapPostToolUse(e copilot.PostToolUseEvent) *portable.PostToolEvent {
	return common.PostToolEvent(envelope(e.Envelope, copilot.PostToolUse.Target()), toolCall(e.NativeToolName(), e.Input()))
}

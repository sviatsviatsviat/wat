package portablecopilot

import (
	"github.com/sviatsviatsviat/wat/internal/agents/copilot"
	portablepretool "github.com/sviatsviatsviat/wat/internal/agents/portable/pretool"
)

func mapPreToolUse(e copilot.PreToolUseEvent) *portablepretool.Event {
	return &portablepretool.Event{
		Envelope: envelope(e.Envelope, copilot.PreToolUse.Target()),
		Tool:     toolCall(e.NativeToolName(), e.Input()),
	}
}

func preToolUseOutput(r *portablepretool.Result) (*copilot.PreToolUseOutput, error) {
	return copilot.PreToolUse.Output(r.Reason), nil
}

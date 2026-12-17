package portablecopilot

import (
	"github.com/sviatsviatsviat/wat/internal/agents/copilot/hooks/tool/pretooluse"
	portablepretool "github.com/sviatsviatsviat/wat/internal/agents/portable/pretool"
)

func mapPreToolUse(e pretooluse.Event) *portablepretool.Event {
	return &portablepretool.Event{
		Envelope: envelope(e.Envelope, pretooluse.Target()),
		Tool:     toolCall(e.NativeToolName(), e.Input()),
	}
}

func preToolUseOutput(r *portablepretool.Result) (*pretooluse.Output, error) {
	return pretooluse.Ask(r.Reason), nil
}

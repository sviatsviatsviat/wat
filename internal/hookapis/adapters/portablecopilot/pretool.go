package portablecopilot

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/tool/pretooluse"
	portablepretool "github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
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

package portableclaude

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	portablepretool "github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
)

func mapPreToolUse(e pretooluse.Event) *portablepretool.Event {
	return &portablepretool.Event{
		Envelope: envelope(e.Envelope, pretooluse.Target()),
		Tool:     model.NewToolCall(e.ToolName, e.ToolInput.Raw(), e.ToolUseID),
	}
}

func preToolUseOutput(r *portablepretool.Result) (*pretooluse.Output, error) {
	return pretooluse.Ask(r.Reason), nil
}

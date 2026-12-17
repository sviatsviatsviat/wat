package portableclaude

import (
	"github.com/sviatsviatsviat/wat/internal/agents/claude/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/agents/portable/model"
	portablepretool "github.com/sviatsviatsviat/wat/internal/agents/portable/pretool"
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

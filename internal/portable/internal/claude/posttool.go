package claude

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/tool/posttooluse"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/model"
)

// MapPostToolUse returns the portable event for the native PostToolUse event e, never nil.
func MapPostToolUse(e posttooluse.Event) *model.PostToolEvent {
	return &model.PostToolEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Tool:     model.NewToolCall(e.ToolName, e.ToolInput.Raw(), e.ToolUseID),
		Result:   &model.ToolResult{Raw: hookkit.CloneBytes(e.ToolResponse), Text: hookkit.RawToText(e.ToolResponse)},
	}
}

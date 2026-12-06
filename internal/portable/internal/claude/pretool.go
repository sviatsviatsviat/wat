package claude

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/model"
)

// MapPreToolUse returns the portable event for the native PreToolUse event e, never nil.
func MapPreToolUse(e pretooluse.Event) *model.PreToolEvent {
	return &model.PreToolEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Tool:     model.NewToolCall(e.ToolName, e.ToolInput.Raw(), e.ToolUseID),
	}
}

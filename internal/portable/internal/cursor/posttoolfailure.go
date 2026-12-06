package cursor

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/posttoolusefailure"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/model"
)

// MapPostToolUseFailure returns the portable event for the native PostToolUseFailure event e, never nil.
func MapPostToolUseFailure(e posttoolusefailure.Event) *model.PostToolFailureEvent {
	return &model.PostToolFailureEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Tool:     model.NewToolCall(e.ToolName, e.ToolInput.Raw(), e.ToolUseID),
		Result: &model.ToolResult{
			Error:       e.ErrorMessage,
			FailureType: e.FailureType,
			DurationMs:  e.DurationMillis(),
			IsInterrupt: e.IsInterrupt,
		},
	}
}

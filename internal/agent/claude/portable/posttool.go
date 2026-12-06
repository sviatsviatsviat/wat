package portable

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/tool/posttooluse"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/tool/posttoolusefailure"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
	"github.com/sviatsviatsviat/wat/internal/portable/model"
	portableposttool "github.com/sviatsviatsviat/wat/internal/portable/posttool"
	portableposttoolfailure "github.com/sviatsviatsviat/wat/internal/portable/posttoolfailure"
)

// MapPostToolUse returns the portable event for the native PostToolUse event e, never nil.
func MapPostToolUse(e posttooluse.Event) *portableposttool.Event {
	result := &model.ToolResult{Raw: hookkit.CloneBytes(e.ToolResponse), Text: hookkit.RawToText(e.ToolResponse)}
	return (*portableposttool.Event)(model.NewToolOutcome(envelope(e.Envelope, e.EventName()), e.ToolName, e.ToolInput.Raw(), e.ToolUseID, result))
}

// MapPostToolUseFailure returns the portable event for the native PostToolUseFailure event e, never nil.
func MapPostToolUseFailure(e posttoolusefailure.Event) *portableposttoolfailure.Event {
	result := &model.ToolResult{
		Error:       e.Error,
		DurationMs:  e.DurationMs,
		IsInterrupt: e.IsInterrupt,
	}
	return (*portableposttoolfailure.Event)(model.NewToolOutcome(envelope(e.Envelope, e.EventName()), e.ToolName, e.ToolInput.Raw(), e.ToolUseID, result))
}

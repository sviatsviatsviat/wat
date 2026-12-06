package portable

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/tool/posttoolusefailure"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable/adapt"
	"github.com/sviatsviatsviat/wat/internal/portable/model"
	portableposttoolfailure "github.com/sviatsviatsviat/wat/internal/portable/posttoolfailure"
)

// MapPostToolUseFailure returns the portable event for the native PostToolUseFailure event e, never nil.
func MapPostToolUseFailure(e posttoolusefailure.Event) *portableposttoolfailure.Event {
	return &portableposttoolfailure.Event{
		Envelope: envelope(e.Envelope, e.EventName()),
		Tool:     model.NewToolCall(e.ToolName, e.ToolInput.Raw(), e.ToolUseID),
		Result: &model.ToolResult{
			Error:       e.Error,
			DurationMs:  e.DurationMs,
			IsInterrupt: e.IsInterrupt,
		},
	}
}

// PostToolUseFailureOutput maps a portable PostToolFailure result to the native
// PostToolUseFailure output.
func PostToolUseFailureOutput(r *portableposttoolfailure.Result) (posttoolusefailure.Output, error) {
	return posttoolusefailure.Context(r.Context), nil
}

// PostToolFailure returns the hook of the portable PostToolFailure event for Claude Code, one native hook per
// native event it covers. A nil run makes every invocation fail.
func PostToolFailure(run portableposttoolfailure.Run) module.Hook {
	return posttoolusefailure.Hook{Run: adapt.Emit(MapPostToolUseFailure, PostToolUseFailureOutput, run)}
}

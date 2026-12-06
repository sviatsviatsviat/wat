package portable

import (
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/tool/posttoolusefailure"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable/adapt"
	"github.com/sviatsviatsviat/wat/internal/portable/model"
	portableposttoolfailure "github.com/sviatsviatsviat/wat/internal/portable/posttoolfailure"
)

// MapPostToolUseFailure returns the portable event for the native PostToolUseFailure event e, never nil.
func MapPostToolUseFailure(e posttoolusefailure.Event) *portableposttoolfailure.Event {
	ev := &portableposttoolfailure.Event{
		Envelope: envelope(e.Envelope, e.EventName()),
		Tool:     model.NewToolCall(e.NativeToolName(), e.Input().Raw(), ""),
	}
	if msg := e.ErrorMessage(); msg != "" {
		ev.Result = &model.ToolResult{Error: msg}
	}
	return ev
}

// PostToolUseFailureOutput maps a portable PostToolFailure result to the native
// PostToolUseFailure output.
func PostToolUseFailureOutput(r *portableposttoolfailure.Result) (posttoolusefailure.Output, error) {
	return posttoolusefailure.Context(r.Context), nil
}

// PostToolFailure returns the hook of the portable PostToolFailure event for GitHub Copilot, one native hook per
// native event it covers. A nil run makes every invocation fail.
func PostToolFailure(run portableposttoolfailure.Run) module.Hook {
	return posttoolusefailure.Hook{Run: adapt.Emit(MapPostToolUseFailure, PostToolUseFailureOutput, run)}
}

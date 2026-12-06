package portable

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/afterfileedit"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/aftermcpexecution"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/posttooluse"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/posttoolusefailure"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/adapt"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	portableposttool "github.com/sviatsviatsviat/wat/internal/hookapis/portable/posttool"
	portableposttoolfailure "github.com/sviatsviatsviat/wat/internal/hookapis/portable/posttoolfailure"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/tools"
)

// MapPostToolUse returns the portable event for the native PostToolUse event e, never nil.
func MapPostToolUse(e posttooluse.Event) *portableposttool.Event {
	result := &model.ToolResult{Text: e.ToolOutput, DurationMs: e.DurationMillis()}
	return (*portableposttool.Event)(model.NewToolOutcome(envelope(e.Envelope, e.EventName()), e.ToolName, e.ToolInput.Raw(), e.ToolUseID, result))
}

// MapAfterMCPExecution returns the portable event for the native AfterMCPExecution event e, never nil.
func MapAfterMCPExecution(e aftermcpexecution.Event) *portableposttool.Event {
	nameNorm, _ := common.NormalizeToolName(e.ToolName)
	toolInput := tools.NewInput(nameNorm, e.ToolName, e.ToolInput.Raw())
	name := e.EventName()
	return &portableposttool.Event{
		Envelope: envelope(e.Envelope, e.EventName()),
		Tool: &model.ToolCall{
			Name:   nameNorm,
			Native: name,
			Input:  toolInput,
			MCP:    true,
		},
		Result: &model.ToolResult{Raw: json.RawMessage(e.ResultJSON), DurationMs: e.DurationMillis()},
	}
}

// MapAfterFileEdit returns the portable event for the native AfterFileEdit event e, never nil.
func MapAfterFileEdit(e afterfileedit.Event) *portableposttool.Event {
	name := e.EventName()
	ev := &portableposttool.Event{
		Envelope: envelope(e.Envelope, e.EventName()),
		Tool:     &model.ToolCall{Name: tools.ToolEdit, Native: name},
	}
	input, err := json.Marshal(map[string]any{
		"file_path": e.FilePath,
		"edits":     e.Edits,
	})
	if err != nil {
		return ev
	}
	editsRaw, err := json.Marshal(e.Edits)
	if err != nil {
		return ev
	}
	ev.Tool.Input = tools.NewInput(tools.ToolEdit, name, input)
	ev.Result = &model.ToolResult{Raw: editsRaw}
	return ev
}

func postTool(run portableposttool.Run) common.Hook {
	return common.Group{
		posttooluse.Hook{Run: adapt.Emit(MapPostToolUse, portableposttool.NativeOutput(posttooluse.Context, func(out posttooluse.Output, text string) posttooluse.Output {
			return out.WithUpdatedMCPOutput(text)
		}), run)},
		aftermcpexecution.Hook{Run: adapt.Observe(MapAfterMCPExecution, run)},
		afterfileedit.Hook{Run: adapt.Observe(MapAfterFileEdit, run)},
	}
}

// MapPostToolUseFailure returns the portable event for the native PostToolUseFailure event e, never nil.
func MapPostToolUseFailure(e posttoolusefailure.Event) *portableposttoolfailure.Event {
	result := &model.ToolResult{
		Error:       e.ErrorMessage,
		FailureType: e.FailureType,
		DurationMs:  e.DurationMillis(),
		IsInterrupt: e.IsInterrupt,
	}
	return (*portableposttoolfailure.Event)(model.NewToolOutcome(envelope(e.Envelope, e.EventName()), e.ToolName, e.ToolInput.Raw(), e.ToolUseID, result))
}

func postToolFailure(run portableposttoolfailure.Run) common.Hook {
	return posttoolusefailure.Hook{Run: adapt.Observe(MapPostToolUseFailure, run)}
}

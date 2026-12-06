package portable

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable/adapt"
	portableposttool "github.com/sviatsviatsviat/wat/internal/portable/posttool"

	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/afterfileedit"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/aftermcpexecution"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/posttooluse"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
	"github.com/sviatsviatsviat/wat/internal/portable/model"
	"github.com/sviatsviatsviat/wat/internal/portable/tools"
)

// MapPostToolUse returns the portable event for the native PostToolUse event e, never nil.
func MapPostToolUse(e posttooluse.Event) *portableposttool.Event {
	return &portableposttool.Event{
		Envelope: envelope(e.Envelope, e.EventName()),
		Tool:     model.NewToolCall(e.ToolName, e.ToolInput.Raw(), e.ToolUseID),
		Result:   &model.ToolResult{Text: e.ToolOutput, DurationMs: e.DurationMillis()},
	}
}

// MapAfterMCPExecution returns the portable event for the native AfterMCPExecution event e, never nil.
func MapAfterMCPExecution(e aftermcpexecution.Event) *portableposttool.Event {
	nameNorm, _ := hookkit.NormalizeToolName(e.ToolName)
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

// PostToolUseOutput maps a portable PostTool result to the native postToolUse
// output.
func PostToolUseOutput(r *portableposttool.Result) (posttooluse.Output, error) {
	out := posttooluse.Context(r.Context)
	if r.UpdatedOutput != "" {
		out = out.WithUpdatedMCPOutput(r.UpdatedOutput)
	}
	return out, nil
}

// PostTool returns the hook of the portable PostTool event for Cursor, one native hook per
// native event it covers. A nil run makes every invocation fail.
func PostTool(run portableposttool.Run) module.Hook {
	return module.Group{
		posttooluse.Hook{Run: adapt.Emit(MapPostToolUse, PostToolUseOutput, run)},
		aftermcpexecution.Hook{Run: adapt.Observe(MapAfterMCPExecution, run)},
		afterfileedit.Hook{Run: adapt.Observe(MapAfterFileEdit, run)},
	}
}

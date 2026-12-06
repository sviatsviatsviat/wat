package portable

import (
	"encoding/json"

	sdkcursor "github.com/sviatsviatsviat/wat/internal/hookapis/cursor"

	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/adapt"
	portablepretool "github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/beforemcpexecution"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/beforereadfile"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/beforeshellexecution"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/tools"
)

// MapPreToolUse returns the portable event for the native PreToolUse event e, never nil.
func MapPreToolUse(e pretooluse.Event) *portablepretool.Event {
	ev := &portablepretool.Event{
		Envelope: envelope(e.Envelope, e.EventName()),
		Tool:     model.NewToolCall(e.ToolName, e.ToolInput.Raw(), e.ToolUseID),
	}
	if shell := e.ShellCommand(); shell != "" {
		ev.Tool.Shell = shell
	}
	return ev
}

// MapBeforeShellExecution returns the portable event for the native BeforeShellExecution event e, never nil.
func MapBeforeShellExecution(e beforeshellexecution.Event) *portablepretool.Event {
	return &portablepretool.Event{
		Envelope: envelope(e.Envelope, e.EventName()),
		Tool:     &model.ToolCall{Name: tools.ToolBash, Native: e.EventName(), Shell: e.Command},
	}
}

// MapBeforeMCPExecution returns the portable event for the native BeforeMCPExecution event e, never nil.
func MapBeforeMCPExecution(e beforemcpexecution.Event) *portablepretool.Event {
	nameNorm, _ := common.NormalizeToolName(e.ToolName)
	toolInput := tools.NewInput(nameNorm, e.ToolName, e.ToolInput.Raw())
	return &portablepretool.Event{
		Envelope: envelope(e.Envelope, e.EventName()),
		Tool: &model.ToolCall{
			Name:   nameNorm,
			Native: e.ToolName,
			Input:  toolInput,
			MCP:    true,
		},
	}
}

// MapBeforeReadFile returns the portable event for the native BeforeReadFile event e, never nil.
func MapBeforeReadFile(e beforereadfile.Event) *portablepretool.Event {
	name := e.EventName()
	ev := &portablepretool.Event{
		Envelope: envelope(e.Envelope, e.EventName()),
		Tool:     &model.ToolCall{Name: tools.ToolRead, Native: name},
	}
	input, err := json.Marshal(map[string]any{
		"file_path":   e.FilePath,
		"content":     e.Content,
		"attachments": e.Attachments,
	})
	if err != nil {
		return ev
	}
	ev.Tool.Input = tools.NewInput(tools.ToolRead, name, input)
	return ev
}

// cursorVerdict maps a portable pre-tool result to the common Cursor permission
// response. Cursor applies each event's own ask semantics when it reads it.
func cursorVerdict(r *portablepretool.Result) (sdkcursor.PermissionOutput, error) {
	return portablepretool.Verdict(sdkcursor.AllowPermission, sdkcursor.DenyPermission, sdkcursor.AskPermission, sdkcursor.PermissionOutput.WithUpdatedInput)(r)
}

// BeforeReadFileOutput maps a portable PreTool result to the native
// beforeReadFile output. beforeReadFile has no ask value, so Ask is encoded as
// a denial.
func BeforeReadFileOutput(r *portablepretool.Result) (beforereadfile.Output, error) {
	return portablepretool.Verdict(sdkcursor.AllowPermission, sdkcursor.DenyPermissionWithUserMessage, sdkcursor.DenyPermissionWithUserMessage, beforereadfile.Output.WithUpdatedInput)(r)
}

func preTool(run portablepretool.Run) common.Hook {
	return common.Group{
		pretooluse.Hook{Run: adapt.Emit(MapPreToolUse, cursorVerdict, run)},
		beforeshellexecution.Hook{Run: adapt.Emit(MapBeforeShellExecution, cursorVerdict, run)},
		beforemcpexecution.Hook{Run: adapt.Emit(MapBeforeMCPExecution, cursorVerdict, run)},
		beforereadfile.Hook{Run: adapt.Emit(MapBeforeReadFile, BeforeReadFileOutput, run)},
	}
}

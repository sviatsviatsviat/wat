package portable

import (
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

func mapPreToolUse(e pretooluse.Event) *portablepretool.Event {
	ev := &portablepretool.Event{
		Envelope: envelope(e.Envelope, e.EventName()),
		Tool:     model.NewToolCall(e.ToolName, e.ToolInput.Raw(), e.ToolUseID),
	}
	if shell := e.ShellCommand(); shell != "" {
		ev.Tool.Shell = shell
	}
	return ev
}

func mapBeforeShellExecution(e beforeshellexecution.Event) *portablepretool.Event {
	return &portablepretool.Event{
		Envelope: envelope(e.Envelope, e.EventName()),
		Tool:     &model.ToolCall{Name: tools.ToolBash, Native: e.EventName(), Shell: e.Command},
	}
}

func mapBeforeMCPExecution(e beforemcpexecution.Event) *portablepretool.Event {
	nameNorm, _ := common.NormalizeToolName(e.ToolName)
	return &portablepretool.Event{
		Envelope: envelope(e.Envelope, e.EventName()),
		Tool: &model.ToolCall{
			Name:   nameNorm,
			Native: e.ToolName,
			Input:  tools.NewInput(nameNorm, e.ToolInput.Raw()),
			MCP:    true,
		},
	}
}

func mapBeforeReadFile(e beforereadfile.Event) *portablepretool.Event {
	return &portablepretool.Event{
		Envelope: envelope(e.Envelope, e.EventName()),
		Tool:     &model.ToolCall{Name: tools.ToolRead, Native: e.EventName()},
	}
}

func cursorVerdict(r *portablepretool.Result) (*sdkcursor.PermissionOutput, error) {
	// Cursor applies each event's own ask semantics when it reads the response.
	return sdkcursor.AskPermission(r.Reason), nil
}

func beforeReadFileOutput(r *portablepretool.Result) (*beforereadfile.Output, error) {
	// beforeReadFile has no ask value, so Ask is encoded as a denial.
	return sdkcursor.DenyPermissionWithUserMessage(r.Reason), nil
}

func preTool(run portablepretool.Run) common.Hook {
	return common.Group{
		pretooluse.Hook{Run: adapt.Emit(mapPreToolUse, cursorVerdict, run)},
		beforeshellexecution.Hook{Run: adapt.Emit(mapBeforeShellExecution, cursorVerdict, run)},
		beforemcpexecution.Hook{Run: adapt.Emit(mapBeforeMCPExecution, cursorVerdict, run)},
		beforereadfile.Hook{Run: adapt.Emit(mapBeforeReadFile, beforeReadFileOutput, run)},
	}
}

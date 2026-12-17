package portablecursor

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/event"

	"github.com/sviatsviatsviat/wat/internal/hookapis/adapters"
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
		Envelope: envelope(e.Envelope, pretooluse.Target()),
		Tool:     model.NewToolCall(e.ToolName, e.ToolInput.Raw(), e.ToolUseID),
	}
	if shell := e.ShellCommand(); shell != "" {
		ev.Tool.Shell = shell
	}
	return ev
}

func mapBeforeShellExecution(e beforeshellexecution.Event) *portablepretool.Event {
	return &portablepretool.Event{
		Envelope: envelope(e.Envelope, beforeshellexecution.Target()),
		Tool:     &model.ToolCall{Name: tools.ToolBash, Native: beforeshellexecution.Target().Event, Shell: e.Command},
	}
}

func mapBeforeMCPExecution(e beforemcpexecution.Event) *portablepretool.Event {
	nameNorm, _ := common.NormalizeToolName(e.ToolName)
	return &portablepretool.Event{
		Envelope: envelope(e.Envelope, beforemcpexecution.Target()),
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
		Envelope: envelope(e.Envelope, beforereadfile.Target()),
		Tool:     &model.ToolCall{Name: tools.ToolRead, Native: beforereadfile.Target().Event},
	}
}

func cursorVerdict(r *portablepretool.Result) (*event.PermissionOutput, error) {
	// Cursor applies each event's own ask semantics when it reads the response.
	return event.AskPermission(r.Reason), nil
}

func beforeReadFileOutput(r *portablepretool.Result) (*beforereadfile.Output, error) {
	// beforeReadFile has no ask value, so Ask is encoded as a denial.
	return event.DenyPermissionUserMessage(r.Reason), nil
}

func preTool(h common.Hook) []common.Hook {
	return []common.Hook{
		common.NewHook(pretooluse.Target(), adapters.Emit(mapPreToolUse, cursorVerdict, h)),
		common.NewHook(beforeshellexecution.Target(), adapters.Emit(mapBeforeShellExecution, cursorVerdict, h)),
		common.NewHook(beforemcpexecution.Target(), adapters.Emit(mapBeforeMCPExecution, cursorVerdict, h)),
		common.NewHook(beforereadfile.Target(), adapters.Emit(mapBeforeReadFile, beforeReadFileOutput, h)),
	}
}

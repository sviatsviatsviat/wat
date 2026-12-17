package portablecursor

import (
	"github.com/sviatsviatsviat/wat/internal/agents/common"
	"github.com/sviatsviatsviat/wat/internal/agents/cursor"
	"github.com/sviatsviatsviat/wat/internal/agents/portable/model"
	portablepretool "github.com/sviatsviatsviat/wat/internal/agents/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/agents/portable/tools"
	"github.com/sviatsviatsviat/wat/internal/core/adapters"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

func mapPreToolUse(e cursor.PreToolUseEvent) *portablepretool.Event {
	ev := &portablepretool.Event{
		Envelope: envelope(e.Envelope, cursor.PreToolUseTarget()),
		Tool:     model.NewToolCall(e.ToolName, e.ToolInput.Raw(), e.ToolUseID),
	}
	if shell := e.ShellCommand(); shell != "" {
		ev.Tool.Shell = shell
	}
	return ev
}

func mapBeforeShellExecution(e cursor.BeforeShellExecutionEvent) *portablepretool.Event {
	return &portablepretool.Event{
		Envelope: envelope(e.Envelope, cursor.BeforeShellExecutionTarget()),
		Tool:     &model.ToolCall{Name: tools.ToolBash, Native: cursor.BeforeShellExecutionTarget().Event, Shell: e.Command},
	}
}

func mapBeforeMCPExecution(e cursor.BeforeMCPExecutionEvent) *portablepretool.Event {
	nameNorm, _ := common.NormalizeToolName(e.ToolName)
	return &portablepretool.Event{
		Envelope: envelope(e.Envelope, cursor.BeforeMCPExecutionTarget()),
		Tool: &model.ToolCall{
			Name:   nameNorm,
			Native: e.ToolName,
			Input:  tools.NewInput(nameNorm, e.ToolInput.Raw()),
			MCP:    true,
		},
	}
}

func mapBeforeReadFile(e cursor.BeforeReadFileEvent) *portablepretool.Event {
	return &portablepretool.Event{
		Envelope: envelope(e.Envelope, cursor.BeforeReadFileTarget()),
		Tool:     &model.ToolCall{Name: tools.ToolRead, Native: cursor.BeforeReadFileTarget().Event},
	}
}

func cursorVerdict(r *portablepretool.Result) (*cursor.PermissionOutput, error) {
	// Cursor applies each event's own ask semantics when it reads the response.
	return cursor.AskPermission(r.Reason), nil
}

func beforeReadFileOutput(r *portablepretool.Result) (*cursor.PermissionOutput, error) {
	// beforeReadFile has no ask value, so Ask is encoded as a denial.
	return cursor.DenyPermissionUserMessage(r.Reason), nil
}

func preTool(h hooks.Hook) []hooks.Hook {
	return []hooks.Hook{
		hooks.NewHook(cursor.PreToolUseTarget(), adapters.Emit(mapPreToolUse, cursorVerdict, h)),
		hooks.NewHook(cursor.BeforeShellExecutionTarget(), adapters.Emit(mapBeforeShellExecution, cursorVerdict, h)),
		hooks.NewHook(cursor.BeforeMCPExecutionTarget(), adapters.Emit(mapBeforeMCPExecution, cursorVerdict, h)),
		hooks.NewHook(cursor.BeforeReadFileTarget(), adapters.Emit(mapBeforeReadFile, beforeReadFileOutput, h)),
	}
}

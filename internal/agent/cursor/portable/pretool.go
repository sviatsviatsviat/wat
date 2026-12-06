package portable

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable/adapt"
	portablepretool "github.com/sviatsviatsviat/wat/internal/portable/pretool"

	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/beforemcpexecution"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/beforereadfile"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/beforeshellexecution"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
	"github.com/sviatsviatsviat/wat/internal/portable/model"
	"github.com/sviatsviatsviat/wat/internal/portable/tools"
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
	nameNorm, _ := hookkit.NormalizeToolName(e.ToolName)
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

// PreToolUseOutput maps a portable PreTool result to the native preToolUse output.
func PreToolUseOutput(r *portablepretool.Result) (pretooluse.Output, error) {
	return portablepretool.Verdict(pretooluse.Allow, pretooluse.Deny, pretooluse.Ask, pretooluse.Output.WithUpdatedInput)(r)
}

// BeforeShellExecutionOutput maps a portable PreTool result to the native beforeShellExecution output.
func BeforeShellExecutionOutput(r *portablepretool.Result) (beforeshellexecution.Output, error) {
	return portablepretool.Verdict(beforeshellexecution.Allow, beforeshellexecution.Deny, beforeshellexecution.Ask, beforeshellexecution.Output.WithUpdatedInput)(r)
}

// BeforeMCPExecutionOutput maps a portable PreTool result to the native beforeMCPExecution output.
func BeforeMCPExecutionOutput(r *portablepretool.Result) (beforemcpexecution.Output, error) {
	return portablepretool.Verdict(beforemcpexecution.Allow, beforemcpexecution.Deny, beforemcpexecution.Ask, beforemcpexecution.Output.WithUpdatedInput)(r)
}

// BeforeReadFileOutput maps a portable PreTool result to the native
// beforeReadFile output. beforeReadFile has no ask value, so Ask is encoded as
// a denial.
func BeforeReadFileOutput(r *portablepretool.Result) (beforereadfile.Output, error) {
	return portablepretool.Verdict(beforereadfile.Allow, beforereadfile.Deny, beforereadfile.SoftDeny, beforereadfile.Output.WithUpdatedInput)(r)
}

// PreTool returns the hook of the portable PreTool event for Cursor, one native hook per
// native event it covers. A nil run makes every invocation fail.
func PreTool(run portablepretool.Run) module.Hook {
	return module.Group{
		pretooluse.Hook{Run: adapt.Emit(MapPreToolUse, PreToolUseOutput, run)},
		beforeshellexecution.Hook{Run: adapt.Emit(MapBeforeShellExecution, BeforeShellExecutionOutput, run)},
		beforemcpexecution.Hook{Run: adapt.Emit(MapBeforeMCPExecution, BeforeMCPExecutionOutput, run)},
		beforereadfile.Hook{Run: adapt.Emit(MapBeforeReadFile, BeforeReadFileOutput, run)},
	}
}

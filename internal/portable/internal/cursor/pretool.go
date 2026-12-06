package cursor

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/beforemcpexecution"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/beforereadfile"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/beforeshellexecution"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/model"
	"github.com/sviatsviatsviat/wat/internal/portable/tools"
)

// MapPreToolUse returns the portable event for the native PreToolUse event e, never nil.
func MapPreToolUse(e pretooluse.Event) *model.PreToolEvent {
	ev := &model.PreToolEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Tool:     model.NewToolCall(e.ToolName, e.ToolInput.Raw(), e.ToolUseID),
	}
	if shell := e.ShellCommand(); shell != "" {
		ev.Tool.Shell = shell
	}
	return ev
}

// MapBeforeShellExecution returns the portable event for the native BeforeShellExecution event e, never nil.
func MapBeforeShellExecution(e beforeshellexecution.Event) *model.PreToolEvent {
	return &model.PreToolEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Tool:     &model.ToolCall{Name: tools.ToolBash, Native: e.EventName(), Shell: e.Command},
	}
}

// MapBeforeMCPExecution returns the portable event for the native BeforeMCPExecution event e, never nil.
func MapBeforeMCPExecution(e beforemcpexecution.Event) *model.PreToolEvent {
	nameNorm, _ := hookkit.NormalizeToolName(e.ToolName)
	toolInput := tools.NewInput(nameNorm, e.ToolName, e.ToolInput.Raw())
	return &model.PreToolEvent{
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
func MapBeforeReadFile(e beforereadfile.Event) *model.PreToolEvent {
	name := e.EventName()
	ev := &model.PreToolEvent{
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

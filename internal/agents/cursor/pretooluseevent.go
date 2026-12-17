package cursor

import (
	"github.com/sviatsviatsviat/wat/internal/agents/common"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// PreToolUseEvent is the preToolUse hook event.
type PreToolUseEvent struct {
	Envelope
	ToolFields
}

// ShellCommand extracts the shell command when the tool is Shell.
func (e PreToolUseEvent) ShellCommand() string {
	if e.ToolName != "Shell" && e.ToolName != "shell" {
		return ""
	}
	return common.ExtractShellCommand(e.ToolInput.Raw())
}

const preToolUseEventName = "preToolUse"

// PreToolUseTarget is the target of the preToolUse hook event.
func PreToolUseTarget() hooks.Target {
	return hooks.Target{Agent: Dialect, Event: preToolUseEventName}
}

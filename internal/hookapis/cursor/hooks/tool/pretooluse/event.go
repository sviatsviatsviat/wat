package pretooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
)

const hookEventName = "preToolUse"

// Event is the preToolUse hook event.
type Event struct {
	common.EventMetadata[cursorPreToolUseEvent] `json:"-"`
	event.Envelope
	event.ToolFields
}

// ShellCommand extracts the shell command when the tool is Shell.
func (e Event) ShellCommand() string {
	if e.ToolName != "Shell" && e.ToolName != "shell" {
		return ""
	}
	return common.ExtractShellCommand(e.ToolInput.Raw())
}

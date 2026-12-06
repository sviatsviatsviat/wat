package pretooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/runtime"
)

const hookEventName = "preToolUse"

// Event is the preToolUse hook event.
type Event struct {
	common.EventMetadata[cursorPreToolUseEvent] `json:"-"`
	event.Envelope
	event.ToolFields
	// AgentMessage is the pre-call narrative from the agent when present.
	AgentMessage string `json:"agent_message"`
}

// ShellCommand extracts the shell command when the tool is Shell.
func (e Event) ShellCommand() string {
	if e.ToolName != "Shell" && e.ToolName != "shell" {
		return ""
	}
	return common.ExtractShellCommand(e.ToolInput.Raw())
}

// Target returns the Cursor preToolUse hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return cursorPreToolUseEvent{}.Target() }

type cursorPreToolUseEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorPreToolUseEvent) Target() common.Target {
	return common.BoundEventTarget(runtime.Codec, hookEventName, (*Event).BindToolInput)
}

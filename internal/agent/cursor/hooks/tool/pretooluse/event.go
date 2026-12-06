package pretooluse

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "preToolUse"

// Event is the preToolUse hook event.
type Event struct {
	hookkit.EventMetadata[cursorPreToolUseEvent] `json:"-"`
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
	return hookkit.ExtractShellCommand(e.ToolInput.Raw())
}

// Target returns the Cursor preToolUse hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return cursorPreToolUseEvent{}.Target() }

type cursorPreToolUseEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorPreToolUseEvent) Target() hookkit.Target {
	return hookkit.BoundEventTarget(runtime.Codec, hookEventName, (*Event).BindToolInput)
}

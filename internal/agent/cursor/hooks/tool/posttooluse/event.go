package posttooluse

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "postToolUse"

// Event is the postToolUse hook event.
type Event struct {
	hookkit.EventMetadata[cursorPostToolUseEvent] `json:"-"`
	event.Envelope
	event.TimedToolFields
	// ToolOutput is the tool output text.
	ToolOutput string `json:"tool_output"`
}

// Target returns the Cursor postToolUse hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return cursorPostToolUseEvent{}.Target() }

type cursorPostToolUseEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorPostToolUseEvent) Target() hookkit.Target {
	return hookkit.BoundEventTarget(runtime.Codec, hookEventName, (*Event).BindTimedTool)
}

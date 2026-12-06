package posttooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/runtime"
)

const hookEventName = "postToolUse"

// Event is the postToolUse hook event.
type Event struct {
	common.EventMetadata[cursorPostToolUseEvent] `json:"-"`
	event.Envelope
	event.TimedToolFields
	// ToolOutput is the tool output text.
	ToolOutput string `json:"tool_output"`
}

// Target returns the Cursor postToolUse hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return cursorPostToolUseEvent{}.Target() }

type cursorPostToolUseEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorPostToolUseEvent) Target() common.Target {
	return common.BoundEventTarget(runtime.Codec, hookEventName, (*Event).BindTimedTool)
}

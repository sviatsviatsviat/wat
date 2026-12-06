package pretooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const hookEventName = "PreToolUse"

// Event is the PreToolUse hook event.
type Event struct {
	common.EventMetadata[claudePreToolUseEvent] `json:"-"`
	event.Envelope
	event.ToolFields
}

// Target returns the Claude Code PreToolUse hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return claudePreToolUseEvent{}.Target() }

type claudePreToolUseEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudePreToolUseEvent) Target() common.Target {
	return common.BoundEventTarget(runtime.Codec, hookEventName, (*Event).BindToolInput)
}

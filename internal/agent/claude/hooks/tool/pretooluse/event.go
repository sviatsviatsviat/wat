package pretooluse

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "PreToolUse"

// Event is the PreToolUse hook event.
type Event struct {
	hookkit.EventMetadata[claudePreToolUseEvent] `json:"-"`
	event.Envelope
	event.ToolFields
}

// Target returns the Claude Code PreToolUse hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return claudePreToolUseEvent{}.Target() }

type claudePreToolUseEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudePreToolUseEvent) Target() hookkit.Target {
	return hookkit.BoundEventTarget(runtime.Codec, hookEventName, (*Event).BindToolInput)
}

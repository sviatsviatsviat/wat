package taskcreated

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"

	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
)

const hookEventName = "TaskCreated"

// Event is the TaskCreated hook event.
type Event struct {
	hookkit.EventMetadata[claudeTaskCreatedEvent] `json:"-"`
	event.Envelope
	event.TaskFields
}

// Target returns the Claude Code TaskCreated hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return claudeTaskCreatedEvent{}.Target() }

type claudeTaskCreatedEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeTaskCreatedEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}

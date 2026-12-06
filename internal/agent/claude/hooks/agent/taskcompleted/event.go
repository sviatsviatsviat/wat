package taskcompleted

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"

	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
)

const hookEventName = "TaskCompleted"

// Event is the TaskCompleted hook event.
type Event struct {
	hookkit.EventMetadata[claudeTaskCompletedEvent] `json:"-"`
	event.Envelope
	event.TaskFields
}

// Target returns the Claude Code TaskCompleted hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return claudeTaskCompletedEvent{}.Target() }

type claudeTaskCompletedEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeTaskCompletedEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}

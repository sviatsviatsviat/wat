package taskcompleted

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
)

const hookEventName = "TaskCompleted"

// Event is the TaskCompleted hook event.
type Event struct {
	common.EventMetadata[claudeTaskCompletedEvent] `json:"-"`
	event.Envelope
	event.TaskFields
}

// Target returns the Claude Code TaskCompleted hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return claudeTaskCompletedEvent{}.Target() }

type claudeTaskCompletedEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeTaskCompletedEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}

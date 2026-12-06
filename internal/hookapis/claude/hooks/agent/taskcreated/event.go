package taskcreated

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
)

const hookEventName = "TaskCreated"

// Event is the TaskCreated hook event.
type Event struct {
	common.EventMetadata[claudeTaskCreatedEvent] `json:"-"`
	event.Envelope
	event.TaskFields
}

// Target returns the Claude Code TaskCreated hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return claudeTaskCreatedEvent{}.Target() }

type claudeTaskCreatedEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeTaskCreatedEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}

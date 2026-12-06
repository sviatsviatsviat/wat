package taskcompleted

import (
	"github.com/sviatsviatsviat/wat/internal/hookkit"

	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
)

// Event is the TaskCompleted hook event.
type Event struct {
	event.Envelope
	event.TaskFields
}

// EventName returns the hook event name.
func (Event) EventName() string { return event.TaskCompleted }

// register registers this hook event decoder on c.
func register(c *hookkit.Codec) {
	c.Register(event.TaskCompleted, hookkit.EventDecoder[Event](c))
}

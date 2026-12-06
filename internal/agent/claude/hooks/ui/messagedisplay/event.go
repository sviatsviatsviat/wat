package messagedisplay

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Event is the MessageDisplay hook event.
type Event struct {
	event.Envelope
	// TurnID is the turn identifier.
	TurnID string `json:"turn_id"`
	// MessageID is the message identifier.
	MessageID string `json:"message_id"`
	// Index is the message index in the turn.
	Index int `json:"index"`
	// Final is true when this is the final delta.
	Final bool `json:"final"`
	// Delta is the streamed message delta.
	Delta string `json:"delta"`
}

// EventName returns the hook event name.
func (Event) EventName() string { return event.MessageDisplay }

// Target returns the Claude Code MessageDisplay hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target {
	return hookkit.Target{Agent: runtime.Dialect, Event: event.MessageDisplay, Decode: hookkit.EventDecoder[Event](runtime.Codec)}
}

// Target returns the package-level Target, which lets the generic Hook name the
// event it handles.
func (Event) Target() hookkit.Target { return Target() }

// register registers this hook event decoder on c.
func register(c *hookkit.Codec) {
	c.Register(event.MessageDisplay, Target().Decode)
}

package elicitationresult

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"

	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
)

// Event is the ElicitationResult hook event.
type Event struct {
	event.Envelope
	event.ElicitationFields
	// Action is the user action (accept, decline, cancel).
	Action string `json:"action"`
	// Content is the response content JSON when provided.
	Content json.RawMessage `json:"content"`
}

// EventName returns the hook event name.
func (Event) EventName() string { return event.ElicitationResult }

// Target returns the Claude Code ElicitationResult hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target {
	return hookkit.Target{Agent: runtime.Dialect, Event: event.ElicitationResult, Decode: hookkit.EventDecoder[Event](runtime.Codec)}
}

// Target returns the package-level Target, which lets the generic Hook name the
// event it handles.
func (Event) Target() hookkit.Target { return Target() }

// register registers this hook event decoder on c.
func register(c *hookkit.Codec) {
	c.Register(event.ElicitationResult, Target().Decode)
}

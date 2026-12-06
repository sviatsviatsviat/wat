package elicitation

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Event is the Elicitation hook event.
type Event struct {
	event.Envelope
	event.ElicitationFields
	// Message is the elicitation prompt shown to the user.
	Message string `json:"message"`
	// URL is the browser authentication URL for url-mode elicitation.
	URL string `json:"url"`
	// RequestedSchema is the requested form input schema JSON when provided.
	RequestedSchema json.RawMessage `json:"requested_schema"`
}

// EventName returns the hook event name.
func (Event) EventName() string { return event.Elicitation }

// Target returns the Claude Code Elicitation hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target {
	return hookkit.Target{Agent: runtime.Dialect, Event: event.Elicitation, Decode: hookkit.EventDecoder[Event](runtime.Codec)}
}

// Target returns the package-level Target, which lets the generic Hook name the
// event it handles.
func (Event) Target() hookkit.Target { return Target() }

// register registers this hook event decoder on c.
func register(c *hookkit.Codec) {
	c.Register(event.Elicitation, Target().Decode)
}

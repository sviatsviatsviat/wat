package stopfailure

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Event is the StopFailure hook event.
type Event struct {
	event.Envelope
	// Error is the error category used for matcher filtering (rate_limit, overloaded, …).
	Error string `json:"error"`
	// ErrorDetails holds additional error detail when available.
	ErrorDetails string `json:"error_details"`
	// LastAssistantMessage is the rendered API error text shown in the conversation.
	LastAssistantMessage string `json:"last_assistant_message"`
}

// EventName returns the hook event name.
func (Event) EventName() string { return event.StopFailure }

// Target returns the Claude Code StopFailure hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target {
	return hookkit.Target{Agent: runtime.Dialect, Event: event.StopFailure, Decode: hookkit.EventDecoder[Event](runtime.Codec)}
}

// Target returns the package-level Target, which lets the generic Hook name the
// event it handles.
func (Event) Target() hookkit.Target { return Target() }

// register registers this hook event decoder on c.
func register(c *hookkit.Codec) {
	c.Register(event.StopFailure, Target().Decode)
}

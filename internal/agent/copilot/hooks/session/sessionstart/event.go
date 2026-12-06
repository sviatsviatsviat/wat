package sessionstart

import (
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Event is the SessionStart hook event.
type Event struct {
	event.Envelope
	// Source is the session start source.
	Source string `json:"source"`
	// InitialPromptValue is the initial prompt.
	InitialPromptValue string `json:"initial_prompt"`
}

// EventName returns the canonical hook event name.
func (Event) EventName() string { return event.SessionStart }

// InitialPrompt returns the initial prompt.
func (e Event) InitialPrompt() string {
	return e.InitialPromptValue
}

// Target returns the GitHub Copilot SessionStart hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target {
	return hookkit.Target{Agent: runtime.Dialect, Event: event.SessionStart, Decode: hookkit.EventDecoder[Event](runtime.Codec)}
}

// Target returns the package-level Target, which lets the generic Hook name the
// event it handles.
func (Event) Target() hookkit.Target { return Target() }

// register registers this hook event decoder on c.
func register(c *hookkit.Codec) {
	c.Register(event.SessionStart, Target().Decode)
}

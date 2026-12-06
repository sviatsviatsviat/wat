package sessionstart

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Event is the SessionStart hook event.
type Event struct {
	event.Envelope
	// Source is the session start source (startup, resume, clear, compact).
	Source string `json:"source"`
	// Model is the model name when provided.
	Model string `json:"model,omitempty"`
	// SessionTitle is the session title when provided.
	SessionTitle string `json:"session_title,omitempty"`
}

// EventName returns the hook event name.
func (Event) EventName() string { return event.SessionStart }

// Target returns the Claude Code SessionStart hook target: its agent, its native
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

package cwdchanged

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Event is the CwdChanged hook event.
type Event struct {
	event.Envelope
	// NewCwd is the new working directory.
	NewCwd string `json:"new_cwd"`
	// OldCwd is the previous working directory.
	OldCwd string `json:"old_cwd,omitempty"`
}

// EventName returns the hook event name.
func (Event) EventName() string { return event.CwdChanged }

// register registers this hook event decoder on c.
func register(c *hookkit.Codec) {
	c.Register(event.CwdChanged, hookkit.EventDecoder[Event](c))
}

package precompact

import (
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Event is the PreCompact hook event.
type Event struct {
	event.Envelope
	// Trigger is the compaction trigger.
	Trigger string `json:"trigger"`
	// CustomInstructions are user-provided compaction instructions.
	CustomInstructions string `json:"custom_instructions"`
}

// EventName returns the canonical hook event name.
func (Event) EventName() string { return event.PreCompact }

// Instructions returns custom compaction instructions.
func (e Event) Instructions() string {
	return e.CustomInstructions
}

// register registers this hook event decoder on c.
func register(c *hookkit.Codec) {
	c.Register(event.PreCompact, hookkit.EventDecoder[Event](c))
}

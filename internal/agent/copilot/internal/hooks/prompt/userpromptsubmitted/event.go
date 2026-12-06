package userpromptsubmitted

import (
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Event is the UserPromptSubmitted hook event.
type Event struct {
	event.Envelope
	// Prompt is the submitted user prompt text.
	Prompt string `json:"prompt"`
}

// EventName returns the canonical hook event name.
func (Event) EventName() string { return event.UserPromptSubmitted }

// register registers this hook event decoder on c.
func register(c *hookkit.Codec) {
	c.Register(event.UserPromptSubmitted, hookkit.EventDecoder[Event](c))
}

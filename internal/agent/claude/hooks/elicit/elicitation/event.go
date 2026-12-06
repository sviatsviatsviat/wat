package elicitation

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "Elicitation"

// Event is the Elicitation hook event.
type Event struct {
	hookkit.EventMetadata[claudeElicitationEvent] `json:"-"`
	event.Envelope
	event.ElicitationFields
	// Message is the elicitation prompt shown to the user.
	Message string `json:"message"`
	// URL is the browser authentication URL for url-mode elicitation.
	URL string `json:"url"`
	// RequestedSchema is the requested form input schema JSON when provided.
	RequestedSchema json.RawMessage `json:"requested_schema"`
}

// Target returns the Claude Code Elicitation hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return claudeElicitationEvent{}.Target() }

type claudeElicitationEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeElicitationEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}

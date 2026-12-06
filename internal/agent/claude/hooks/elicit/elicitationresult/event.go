package elicitationresult

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"

	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
)

const hookEventName = "ElicitationResult"

// Event is the ElicitationResult hook event.
type Event struct {
	hookkit.EventMetadata[claudeElicitationResultEvent] `json:"-"`
	event.Envelope
	event.ElicitationFields
	// Action is the user action (accept, decline, cancel).
	Action string `json:"action"`
	// Content is the response content JSON when provided.
	Content json.RawMessage `json:"content"`
}

// Target returns the Claude Code ElicitationResult hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return claudeElicitationResultEvent{}.Target() }

type claudeElicitationResultEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeElicitationResultEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}

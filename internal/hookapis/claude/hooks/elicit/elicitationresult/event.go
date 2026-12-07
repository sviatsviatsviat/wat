package elicitationresult

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
)

const hookEventName = "ElicitationResult"

// Event is the ElicitationResult hook event.
type Event struct {
	common.EventMetadata[claudeElicitationResultEvent] `json:"-"`
	event.Envelope
	event.ElicitationFields
	// Action is the user action (accept, decline, cancel).
	Action string `json:"action"`
	// Content is the response content JSON when provided.
	Content json.RawMessage `json:"content"`
}

// Target returns the Claude Code ElicitationResult hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return claudeElicitationResultEvent{}.Target() }

package sessionend

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
)

const hookEventName = "SessionEnd"

// Event is the SessionEnd hook event.
type Event struct {
	common.EventMetadata[copilotSessionEndEvent] `json:"-"`
	event.Envelope
	// Reason is the session end reason.
	Reason string `json:"reason"`
}

// Target returns the GitHub Copilot SessionEnd hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return copilotSessionEndEvent{}.Target() }

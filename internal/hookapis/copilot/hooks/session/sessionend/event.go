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

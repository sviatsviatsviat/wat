package sessionend

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const hookEventName = "SessionEnd"

// Event is the SessionEnd hook event.
type Event struct {
	common.EventMetadata[claudeSessionEndEvent] `json:"-"`
	event.Envelope
	// Reason is the session end reason.
	Reason string `json:"reason"`
}

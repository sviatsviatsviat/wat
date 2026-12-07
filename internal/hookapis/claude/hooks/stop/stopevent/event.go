package stopevent

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const hookEventName = "Stop"

// Event is the Stop hook event.
type Event struct {
	common.EventMetadata[claudeStopEvent] `json:"-"`
	event.Envelope
	event.StopActiveFields
}

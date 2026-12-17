package stopevent

import (
	"github.com/sviatsviatsviat/wat/internal/agents/claude/event"
)

const hookEventName = "Stop"

// Event is the Stop hook event.
type Event struct {
	event.Envelope
	event.StopActiveFields
}

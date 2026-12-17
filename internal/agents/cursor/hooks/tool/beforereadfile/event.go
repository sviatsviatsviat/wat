package beforereadfile

import (
	"github.com/sviatsviatsviat/wat/internal/agents/cursor/event"
)

const hookEventName = "beforeReadFile"

// Event is the beforeReadFile hook event.
type Event struct {
	event.Envelope
}

package subagentstop

import (
	"github.com/sviatsviatsviat/wat/internal/agents/claude/event"
)

const hookEventName = "SubagentStop"

// Event is the SubagentStop hook event.
type Event struct {
	event.Envelope
	event.StopActiveFields
}

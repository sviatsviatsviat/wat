package subagentstop

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const hookEventName = "SubagentStop"

// Event is the SubagentStop hook event.
type Event struct {
	common.EventMetadata[claudeSubagentStopEvent] `json:"-"`
	event.Envelope
	event.StopActiveFields
}

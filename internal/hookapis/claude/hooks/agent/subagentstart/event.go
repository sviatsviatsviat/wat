package subagentstart

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const hookEventName = "SubagentStart"

// Event is the SubagentStart hook event.
type Event struct {
	common.EventMetadata[claudeSubagentStartEvent] `json:"-"`
	event.Envelope
}

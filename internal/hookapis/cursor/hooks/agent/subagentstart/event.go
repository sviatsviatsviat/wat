package subagentstart

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
)

const hookEventName = "subagentStart"

// Event is the subagentStart hook event.
type Event struct {
	common.EventMetadata[cursorSubagentStartEvent] `json:"-"`
	event.Envelope
	event.SubagentFields
}

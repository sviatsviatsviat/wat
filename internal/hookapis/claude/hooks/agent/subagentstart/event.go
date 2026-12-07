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

// Target returns the Claude Code SubagentStart hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return claudeSubagentStartEvent{}.Target() }

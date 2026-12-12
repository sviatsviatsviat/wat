package stopevent

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
)

const hookEventName = "stop"

// Event is the stop hook event. Status is completed, aborted, or error.
// LoopCount counts, from 0, the automatic follow-ups this hook has triggered
// in the conversation. Cursor caps them, and subagentStop's, with the
// hooks.json loop_limit option (default 5; null is unlimited), so check it
// before returning FollowUp.
type Event struct {
	common.EventMetadata[cursorStopEvent] `json:"-"`
	event.Envelope
	// Status is the stop status: completed, aborted, or error.
	Status string `json:"status"`
	// LoopCount is how many automatic follow-ups this stop hook has already
	// triggered for the conversation (starts at 0). See the Event comment for
	// the hooks.json loop_limit interaction.
	LoopCount int `json:"loop_count"`
}

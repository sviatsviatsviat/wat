package stopevent

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
)

const hookEventName = "stop"

// Event is the stop event. LoopCount counts this hook's follow-ups from 0;
// check it before FollowUp, as loop_limit caps them (default 5).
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

package stopevent

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/runtime"
)

const hookEventName = "stop"

// Event is the stop hook event.
//
// Status is completed, aborted, or error. LoopCount is how many times this stop
// hook has already triggered an automatic follow-up for the conversation
// (starts at 0). Cursor caps auto follow-ups per script with the hooks.json
// loop_limit option (default 5; null means unlimited); that option is not an
// SDK field. The same loop_limit applies to subagentStop follow-ups. Authors
// that return FollowUp should consult LoopCount against that budget.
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

// Target returns the Cursor stop hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return cursorStopEvent{}.Target() }

type cursorStopEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorStopEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}

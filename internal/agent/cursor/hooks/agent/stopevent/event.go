package stopevent

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Event is the stop hook event.
//
// Status is completed, aborted, or error. LoopCount is how many times this stop
// hook has already triggered an automatic follow-up for the conversation
// (starts at 0). Cursor caps auto follow-ups per script with the hooks.json
// loop_limit option (default 5; null means unlimited); that option is not an
// SDK field. The same loop_limit applies to subagentStop follow-ups. Authors
// that return FollowUp should consult LoopCount against that budget.
type Event struct {
	event.Envelope
	// Status is the stop status: completed, aborted, or error.
	Status string `json:"status"`
	// LoopCount is how many automatic follow-ups this stop hook has already
	// triggered for the conversation (starts at 0). See the Event comment for
	// the hooks.json loop_limit interaction.
	LoopCount int `json:"loop_count"`
}

// EventName returns the canonical hook event name.
func (Event) EventName() string { return event.Stop }

// Target returns the Cursor stop hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target {
	return hookkit.Target{Agent: runtime.Dialect, Event: event.Stop, Decode: hookkit.EventDecoder[Event](runtime.Codec)}
}

// Target returns the package-level Target, which lets the generic Hook name the
// event it handles.
func (Event) Target() hookkit.Target { return Target() }

// register registers this hook event decoder on c.
func register(c *hookkit.Codec) {
	c.Register(event.Stop, Target().Decode)
}

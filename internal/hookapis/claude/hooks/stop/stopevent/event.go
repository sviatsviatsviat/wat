package stopevent

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const hookEventName = "Stop"

// Event is the Stop hook event.
type Event struct {
	common.EventMetadata[claudeStopEvent] `json:"-"`
	event.Envelope
	event.StopActiveFields
}

// Target returns the Claude Code Stop hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return claudeStopEvent{}.Target() }

type claudeStopEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeStopEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}

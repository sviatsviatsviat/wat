package sessionend

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/runtime"
)

const hookEventName = "SessionEnd"

// Event is the SessionEnd hook event.
type Event struct {
	common.EventMetadata[copilotSessionEndEvent] `json:"-"`
	event.Envelope
	// Reason is the session end reason.
	Reason string `json:"reason"`
}

// Target returns the GitHub Copilot SessionEnd hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return copilotSessionEndEvent{}.Target() }

type copilotSessionEndEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (copilotSessionEndEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}

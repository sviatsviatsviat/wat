package precompact

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/runtime"
)

const hookEventName = "PreCompact"

// Event is the PreCompact hook event.
type Event struct {
	common.EventMetadata[copilotPreCompactEvent] `json:"-"`
	event.Envelope
	// Trigger is the compaction trigger.
	Trigger string `json:"trigger"`
	// CustomInstructions are user-provided compaction instructions.
	CustomInstructions string `json:"custom_instructions"`
}

// Instructions returns custom compaction instructions.
func (e Event) Instructions() string {
	return e.CustomInstructions
}

// Target returns the GitHub Copilot PreCompact hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return copilotPreCompactEvent{}.Target() }

type copilotPreCompactEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (copilotPreCompactEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}

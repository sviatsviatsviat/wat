package precompact

import (
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "PreCompact"

// Event is the PreCompact hook event.
type Event struct {
	hookkit.EventMetadata[copilotPreCompactEvent] `json:"-"`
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
func Target() hookkit.Target { return copilotPreCompactEvent{}.Target() }

type copilotPreCompactEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (copilotPreCompactEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}

package setup

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const hookEventName = "Setup"

// Event is the Setup hook event.
type Event struct {
	common.EventMetadata[claudeSetupEvent] `json:"-"`
	event.Envelope
	// Trigger is the setup trigger (init, maintenance).
	Trigger string `json:"trigger"`
}

// Target returns the Claude Code Setup hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return claudeSetupEvent{}.Target() }

type claudeSetupEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeSetupEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}

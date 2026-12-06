package setup

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "Setup"

// Event is the Setup hook event.
type Event struct {
	hookkit.EventMetadata[claudeSetupEvent] `json:"-"`
	event.Envelope
	// Trigger is the setup trigger (init, maintenance).
	Trigger string `json:"trigger"`
}

// Target returns the Claude Code Setup hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return claudeSetupEvent{}.Target() }

type claudeSetupEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeSetupEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}

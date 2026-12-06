package sessionstart

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/runtime"
)

const hookEventName = "SessionStart"

// Event is the SessionStart hook event.
type Event struct {
	common.EventMetadata[copilotSessionStartEvent] `json:"-"`
	event.Envelope
	// Source is the session start source.
	Source string `json:"source"`
	// InitialPromptValue is the initial prompt.
	InitialPromptValue string `json:"initial_prompt"`
}

// InitialPrompt returns the initial prompt.
func (e Event) InitialPrompt() string {
	return e.InitialPromptValue
}

// Target returns the GitHub Copilot SessionStart hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return copilotSessionStartEvent{}.Target() }

type copilotSessionStartEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (copilotSessionStartEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}

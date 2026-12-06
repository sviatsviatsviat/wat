package sessionstart

import (
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "SessionStart"

// Event is the SessionStart hook event.
type Event struct {
	hookkit.EventMetadata[copilotSessionStartEvent] `json:"-"`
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
func Target() hookkit.Target { return copilotSessionStartEvent{}.Target() }

type copilotSessionStartEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (copilotSessionStartEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}

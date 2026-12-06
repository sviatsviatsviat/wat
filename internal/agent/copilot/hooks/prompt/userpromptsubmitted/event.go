package userpromptsubmitted

import (
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "UserPromptSubmit"

// Event is the UserPromptSubmitted hook event.
type Event struct {
	hookkit.EventMetadata[copilotUserPromptSubmitEvent] `json:"-"`
	event.Envelope
	// Prompt is the submitted user prompt text.
	Prompt string `json:"prompt"`
}

// Target returns the GitHub Copilot UserPromptSubmit hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return copilotUserPromptSubmitEvent{}.Target() }

type copilotUserPromptSubmitEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (copilotUserPromptSubmitEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}

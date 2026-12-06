package userpromptsubmitted

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/runtime"
)

const hookEventName = "UserPromptSubmit"

// Event is the UserPromptSubmitted hook event.
type Event struct {
	common.EventMetadata[copilotUserPromptSubmitEvent] `json:"-"`
	event.Envelope
	// Prompt is the submitted user prompt text.
	Prompt string `json:"prompt"`
}

// Target returns the GitHub Copilot UserPromptSubmit hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return copilotUserPromptSubmitEvent{}.Target() }

type copilotUserPromptSubmitEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (copilotUserPromptSubmitEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}

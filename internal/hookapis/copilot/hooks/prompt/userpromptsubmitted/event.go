package userpromptsubmitted

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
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

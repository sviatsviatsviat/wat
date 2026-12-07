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

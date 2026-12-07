package userpromptsubmit

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const hookEventName = "UserPromptSubmit"

// Event is the UserPromptSubmit hook event.
type Event struct {
	common.EventMetadata[claudeUserPromptSubmitEvent] `json:"-"`
	event.Envelope
	// Prompt is the submitted user prompt text.
	Prompt string `json:"prompt"`
}

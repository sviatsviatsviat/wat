package copilot

import (
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/prompt/userpromptsubmitted"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/model"
)

// MapUserPromptSubmitted returns the portable event for the native UserPromptSubmitted event e, never nil.
func MapUserPromptSubmitted(e userpromptsubmitted.Event) *model.UserPromptEvent {
	return &model.UserPromptEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Prompt:   e.Prompt,
	}
}

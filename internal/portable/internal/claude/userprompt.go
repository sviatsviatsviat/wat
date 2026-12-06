package claude

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/prompt/userpromptsubmit"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/model"
)

// MapUserPromptSubmit returns the portable event for the native UserPromptSubmit event e, never nil.
func MapUserPromptSubmit(e userpromptsubmit.Event) *model.UserPromptEvent {
	return &model.UserPromptEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Prompt:   e.Prompt,
	}
}

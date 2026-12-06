package cursor

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/prompt/beforesubmitprompt"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/model"
)

// MapBeforeSubmitPrompt returns the portable event for the native BeforeSubmitPrompt event e, never nil.
func MapBeforeSubmitPrompt(e beforesubmitprompt.Event) *model.UserPromptEvent {
	return &model.UserPromptEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Prompt:   e.Prompt,
	}
}

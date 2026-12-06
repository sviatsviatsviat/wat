package cursor

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/run"

	sdkcursor "github.com/sviatsviatsviat/wat/internal/agent/cursor"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/model"
)

// RegisterUserPrompt registers fn on the Cursor BeforeSubmitPrompt chain.
func RegisterUserPrompt(fn model.UserPromptHandler) run.Hooks {
	if fn == nil {
		return nil
	}
	return sdkcursor.UseHooks().BeforeSubmitPrompt(func(ctx context.Context, hook sdkcursor.BeforeSubmitPrompt, _ sdkcursor.BeforeSubmitPromptResults) (sdkcursor.BeforeSubmitPromptOutput, error) {
		return nil, fn(ctx, *MapBeforeSubmitPrompt(hook))
	})
}

// MapBeforeSubmitPrompt returns the portable event for the native BeforeSubmitPrompt event e, never nil.
func MapBeforeSubmitPrompt(e sdkcursor.BeforeSubmitPrompt) *model.UserPromptEvent {
	return &model.UserPromptEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Prompt:   e.Prompt,
	}
}

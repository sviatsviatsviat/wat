package claude

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/run"

	sdkclaude "github.com/sviatsviatsviat/wat/internal/agent/claude"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/model"
)

// RegisterUserPrompt registers fn on the Claude UserPromptSubmit chain.
func RegisterUserPrompt(fn model.UserPromptHandler) run.Hooks {
	if fn == nil {
		return nil
	}
	return sdkclaude.UseHooks().UserPromptSubmit(func(ctx context.Context, hook sdkclaude.UserPromptSubmit, _ sdkclaude.UserPromptSubmitResults) (sdkclaude.UserPromptSubmitOutput, error) {
		return nil, fn(ctx, *MapUserPromptSubmit(hook))
	})
}

// MapUserPromptSubmit returns the portable event for the native UserPromptSubmit event e, never nil.
func MapUserPromptSubmit(e sdkclaude.UserPromptSubmit) *model.UserPromptEvent {
	return &model.UserPromptEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Prompt:   e.Prompt,
	}
}

package copilot

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/run"

	sdkcopilot "github.com/sviatsviatsviat/wat/internal/agent/copilot"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/model"
)

// RegisterUserPrompt registers fn on the Copilot UserPromptSubmitted chain.
func RegisterUserPrompt(fn model.UserPromptHandler) run.Hooks {
	if fn == nil {
		return nil
	}
	return sdkcopilot.UseHooks().UserPromptSubmitted(func(ctx context.Context, hook sdkcopilot.UserPromptSubmitted) error {
		return fn(ctx, *mapUserPromptSubmitted(hook))
	})
}

func mapUserPromptSubmitted(e sdkcopilot.UserPromptSubmitted) *model.UserPromptEvent {
	return &model.UserPromptEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Prompt:   e.Prompt,
	}
}

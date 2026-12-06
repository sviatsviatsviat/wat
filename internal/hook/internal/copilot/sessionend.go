package copilot

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/run"

	sdkcopilot "github.com/sviatsviatsviat/wat/internal/agent/copilot"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/model"
)

// RegisterSessionEnd registers fn on the Copilot SessionEnd chain.
func RegisterSessionEnd(fn model.SessionEndHandler) run.Hooks {
	if fn == nil {
		return nil
	}
	return sdkcopilot.UseHooks().SessionEnd(func(ctx context.Context, hook sdkcopilot.SessionEnd) error {
		return fn(ctx, *MapSessionEnd(hook))
	})
}

// MapSessionEnd returns the portable event for the native SessionEnd event e, never nil.
func MapSessionEnd(e sdkcopilot.SessionEnd) *model.SessionEndEvent {
	return &model.SessionEndEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Life:     &model.Lifecycle{Reason: e.Reason},
	}
}

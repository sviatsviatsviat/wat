package cursor

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/run"

	sdkcursor "github.com/sviatsviatsviat/wat/internal/agent/cursor"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/model"
)

// RegisterSessionEnd registers fn on the Cursor SessionEnd chain.
func RegisterSessionEnd(fn model.SessionEndHandler) run.Hooks {
	if fn == nil {
		return nil
	}
	return sdkcursor.UseHooks().SessionEnd(func(ctx context.Context, hook sdkcursor.SessionEnd) error {
		return fn(ctx, *MapSessionEnd(hook))
	})
}

// MapSessionEnd returns the portable event for the native SessionEnd event e, never nil.
func MapSessionEnd(e sdkcursor.SessionEnd) *model.SessionEndEvent {
	return &model.SessionEndEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Life:     &model.Lifecycle{Reason: e.Reason, Background: e.IsBackgroundAgent},
	}
}

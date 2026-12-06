package cursor

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/run"

	sdkcursor "github.com/sviatsviatsviat/wat/internal/agent/cursor"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/model"
)

// RegisterPreCompact registers fn on the Cursor PreCompact chain.
func RegisterPreCompact(fn model.PreCompactHandler) run.Hooks {
	if fn == nil {
		return nil
	}
	return sdkcursor.UseHooks().PreCompact(func(ctx context.Context, hook sdkcursor.PreCompact, _ sdkcursor.PreCompactResults) (sdkcursor.PreCompactOutput, error) {
		return nil, fn(ctx, *MapPreCompact(hook))
	})
}

// MapPreCompact returns the portable event for the native PreCompact event e, never nil.
func MapPreCompact(e sdkcursor.PreCompact) *model.PreCompactEvent {
	return &model.PreCompactEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Compact:  &model.CompactInfo{Trigger: e.Trigger},
	}
}

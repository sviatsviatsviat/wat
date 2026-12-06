package copilot

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/run"

	sdkcopilot "github.com/sviatsviatsviat/wat/internal/agent/copilot"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/model"
)

// RegisterPreCompact registers fn on the Copilot PreCompact chain.
func RegisterPreCompact(fn model.PreCompactHandler) run.Hooks {
	if fn == nil {
		return nil
	}
	return sdkcopilot.UseHooks().PreCompact(func(ctx context.Context, hook sdkcopilot.PreCompact) error {
		return fn(ctx, *MapPreCompact(hook))
	})
}

// MapPreCompact returns the portable event for the native PreCompact event e, never nil.
func MapPreCompact(e sdkcopilot.PreCompact) *model.PreCompactEvent {
	return &model.PreCompactEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Compact: &model.CompactInfo{
			Trigger:            e.Trigger,
			CustomInstructions: e.Instructions(),
		},
	}
}

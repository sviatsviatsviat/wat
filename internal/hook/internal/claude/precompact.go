package claude

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/run"

	sdkclaude "github.com/sviatsviatsviat/wat/internal/agent/claude"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/model"
)

// RegisterPreCompact registers fn on the Claude PreCompact chain.
func RegisterPreCompact(fn model.PreCompactHandler) run.Hooks {
	if fn == nil {
		return nil
	}
	return sdkclaude.UseHooks().PreCompact(func(ctx context.Context, hook sdkclaude.PreCompact, _ sdkclaude.PreCompactResults) (sdkclaude.DecisionOutput, error) {
		return nil, fn(ctx, *MapPreCompact(hook))
	})
}

// MapPreCompact returns the portable event for the native PreCompact event e, never nil.
func MapPreCompact(e sdkclaude.PreCompact) *model.PreCompactEvent {
	return &model.PreCompactEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Compact:  &model.CompactInfo{Trigger: e.Trigger, CustomInstructions: e.CustomInstructions},
	}
}

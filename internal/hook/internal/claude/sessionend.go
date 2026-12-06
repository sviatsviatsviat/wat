package claude

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/run"

	sdkclaude "github.com/sviatsviatsviat/wat/internal/agent/claude"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/model"
)

// RegisterSessionEnd registers fn on the Claude SessionEnd chain.
func RegisterSessionEnd(fn model.SessionEndHandler) run.Hooks {
	if fn == nil {
		return nil
	}
	return sdkclaude.UseHooks().SessionEnd(func(ctx context.Context, hook sdkclaude.SessionEnd) error {
		return fn(ctx, *mapSessionEnd(hook))
	})
}

func mapSessionEnd(e sdkclaude.SessionEnd) *model.SessionEndEvent {
	return &model.SessionEndEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Life:     &model.Lifecycle{Reason: e.Reason},
	}
}

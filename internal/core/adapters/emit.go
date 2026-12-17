package adapters

import (
	"context"
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// Emitting binds the event and response mappings for a result hook. The
// constructor returns the one native hook of target, which decodes into N, with
// the rules of Emit.
func Emitting[N, E, R any, O any](target hooks.Target, toEvent func(N) *E, toOutput func(*R) (O, error)) func(hooks.Hook) []hooks.Hook {
	return func(h hooks.Hook) []hooks.Hook {
		return []hooks.Hook{hooks.NewHook(target, Emit(toEvent, toOutput, h))}
	}
}

// Emit returns the run of a hook that runs h, a hook of another agent answering
// *R. A nil from toEvent means no opinion.
func Emit[N, E, R any, O any](toEvent func(N) *E, toOutput func(*R) (O, error), h hooks.Hook) func(context.Context, hooks.Env, N) (O, error) {
	return func(ctx context.Context, env hooks.Env, n N) (O, error) {
		var zero O
		e := toEvent(n)
		if e == nil {
			return zero, nil
		}
		out, err := h.Run(ctx, env, *e)
		if err != nil || out == nil {
			return zero, err
		}
		res, ok := any(out).(*R)
		if !ok {
			return zero, fmt.Errorf("%s %s hook: got result %T, want %T", h.Target.Agent, h.Target.Event, out, res)
		}
		return toOutput(res)
	}
}

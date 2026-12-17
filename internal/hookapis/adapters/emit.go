package adapters

import (
	"context"
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Emitting binds the event and response mappings for a result hook. The
// constructor returns the one native hook of target, which decodes into N, with
// the rules of Emit.
func Emitting[N, E, R any, O any](target common.Target, toEvent func(N) *E, toOutput func(*R) (O, error)) func(common.Hook) []common.Hook {
	return func(h common.Hook) []common.Hook {
		return []common.Hook{common.NewHook(target, Emit(toEvent, toOutput, h))}
	}
}

// Emit returns the run of a native hook that runs h, a portable hook answering
// *R. A nil from toEvent means no opinion.
func Emit[N, E, R any, O any](toEvent func(N) *E, toOutput func(*R) (O, error), h common.Hook) func(context.Context, common.Env, N) (O, error) {
	return func(ctx context.Context, env common.Env, n N) (O, error) {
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

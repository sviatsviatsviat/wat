// Package adapt turns the Run of a portable hook into the Run of a native
// hook.
package adapt

import (
	"context"
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Run is the handler of a portable hook for the portable event E. A nil *R
// means the hook has no opinion; a non-nil error means the hook failed.
type Run[E, R any] func(ctx context.Context, env common.Env, e E) (*R, error)

// Emitting binds the event and response mappings for a result hook. The
// constructor returns the one native hook of N, with the rules of Emit.
func Emitting[N, E common.Event, R any, O common.Output](toEvent func(N) *E, toOutput func(*R) (O, error)) func(common.Hook) []common.Hook {
	return func(h common.Hook) []common.Hook {
		return []common.Hook{common.NewHook(Emit(toEvent, toOutput, h))}
	}
}

// Emit returns the run of a native hook that runs h, a portable hook answering
// *R. A nil from toEvent means no opinion.
func Emit[N, E common.Event, R any, O common.Output](toEvent func(N) *E, toOutput func(*R) (O, error), h common.Hook) func(context.Context, common.Env, N) (O, error) {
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

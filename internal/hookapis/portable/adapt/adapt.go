// Package adapt turns the Run of a portable hook into the Run of a native
// hook. A portable event package declares its hook as a common.Group of native
// hooks, each with a Run built by one of the functions here, so the mapping of
// every native event is fixed when the hook is declared and the native hook
// types do all the invoking.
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
// constructor uses the same invocation rules as Emit.
func Emitting[N common.Event, E, R any, O common.Output](toEvent func(N) *E, toOutput func(*R) (O, error)) func(Run[E, R]) common.Hook {
	return func(run Run[E, R]) common.Hook {
		return common.ResultHook[N, O]{Run: Emit(toEvent, toOutput, run)}
	}
}

// Emit returns the Run of the native hook of N whose agent reads a response.
// toEvent maps the decoded event to the portable one; a nil result means the
// portable event does not cover this payload, so the hook has no opinion and
// run is not called. toOutput maps a non-nil portable result to N's native
// output, or fails when the result cannot be represented. A nil run makes the
// returned function fail.
func Emit[N common.Event, E, R any, O common.Output](toEvent func(N) *E, toOutput func(*R) (O, error), run Run[E, R]) func(context.Context, common.Env, N) (O, error) {
	return func(ctx context.Context, env common.Env, n N) (O, error) {
		var zero O
		if run == nil {
			return zero, errNilRun[N]()
		}
		e := toEvent(n)
		if e == nil {
			return zero, nil
		}
		res, err := run(ctx, env, *e)
		if err != nil || res == nil {
			return zero, err
		}
		return toOutput(res)
	}
}

func errNilRun[N common.Event]() error {
	var zero N
	t := zero.Target()
	return fmt.Errorf("%s %s: Run is nil", t.Agent, t.Event)
}

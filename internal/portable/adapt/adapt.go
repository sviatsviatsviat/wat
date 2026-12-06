// Package adapt turns the Run of a portable hook into the Run of a native
// hook. A portable event package declares its hook as a module.Group of native
// hooks, each with a Run built by one of the functions here, so the mapping of
// every native event is fixed when the hook is declared and the native hook
// types do all the invoking.
package adapt

import (
	"context"
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/hookkit"
	"github.com/sviatsviatsviat/wat/internal/module"
)

// None is the result type of a portable event whose hooks only observe.
type None struct{}

// Run is the handler of a portable hook for the portable event E. A nil *R
// means the hook has no opinion; a non-nil error means the hook failed.
type Run[E, R any] func(ctx context.Context, env module.Env, e E) (*R, error)

// Lift returns run as a Run that has no result, or nil for a nil run, so that
// Emit and the other adapters report the missing Run when the hook is invoked.
func Lift[E any](run func(ctx context.Context, env module.Env, e E) error) Run[E, None] {
	if run == nil {
		return nil
	}
	return func(ctx context.Context, env module.Env, e E) (*None, error) {
		return nil, run(ctx, env, e)
	}
}

// Observing binds a portable observe-only handler to a native observe hook.
// A nil run makes the returned hook fail on invocation.
func Observing[N module.TargetEvent, E any](toEvent func(N) *E) func(func(context.Context, module.Env, E) error) module.Hook {
	return func(run func(context.Context, module.Env, E) error) module.Hook {
		return module.ObserveHook[N]{Run: Observe(toEvent, Lift(run))}
	}
}

// SilentlyObserving binds a portable observe-only handler to a native hook that
// can return a response. The hook always returns a zero response.
func SilentlyObserving[O hookkit.Output, N module.TargetEvent, E any](toEvent func(N) *E) func(func(context.Context, module.Env, E) error) module.Hook {
	return func(run func(context.Context, module.Env, E) error) module.Hook {
		return module.ResultHook[N, O]{Run: Silent[O](toEvent, Lift(run))}
	}
}

// Emitting binds the event and response mappings for a result hook. The
// constructor uses the same invocation rules as Emit.
func Emitting[N module.TargetEvent, E, R any, O hookkit.Output](toEvent func(N) *E, toOutput func(*R) (O, error)) func(Run[E, R]) module.Hook {
	return func(run Run[E, R]) module.Hook {
		return module.ResultHook[N, O]{Run: Emit(toEvent, toOutput, run)}
	}
}

// ContextResult carries text that a portable hook adds to the model's context.
type ContextResult struct {
	// Context is the text to add. Empty adds nothing.
	Context string
}

// EmittingContext binds an event mapping and the native builder for model context.
func EmittingContext[N module.TargetEvent, E any, O hookkit.Output](toEvent func(N) *E, build func(string) O) func(Run[E, ContextResult]) module.Hook {
	return Emitting(toEvent, func(r *ContextResult) (O, error) { return build(r.Context), nil })
}

// Emit returns the Run of the native hook of N whose agent reads a response.
// toEvent maps the decoded event to the portable one; a nil result means the
// portable event does not cover this payload, so the hook has no opinion and
// run is not called. toOutput maps a non-nil portable result to N's native
// output, or fails when the result cannot be represented. A nil run makes the
// returned function fail.
func Emit[N module.TargetEvent, E, R any, O hookkit.Output](toEvent func(N) *E, toOutput func(*R) (O, error), run Run[E, R]) func(context.Context, module.Env, N) (O, error) {
	return func(ctx context.Context, env module.Env, n N) (O, error) {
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

// Silent returns the Run of the native hook of N whose agent reads a response
// that the portable result cannot influence: run's result is dropped and the
// output is always the zero O, which means no opinion.
func Silent[O hookkit.Output, N module.TargetEvent, E, R any](toEvent func(N) *E, run Run[E, R]) func(context.Context, module.Env, N) (O, error) {
	return Emit(toEvent, func(*R) (O, error) {
		var zero O
		return zero, nil
	}, run)
}

// Observe returns the Run of the native hook of N whose agent reads no
// response: run's result is dropped. A nil run makes the returned function
// fail.
func Observe[N module.TargetEvent, E, R any](toEvent func(N) *E, run Run[E, R]) func(context.Context, module.Env, N) error {
	return func(ctx context.Context, env module.Env, n N) error {
		if run == nil {
			return errNilRun[N]()
		}
		e := toEvent(n)
		if e == nil {
			return nil
		}
		_, err := run(ctx, env, *e)
		return err
	}
}

func errNilRun[N module.TargetEvent]() error {
	var zero N
	t := zero.Target()
	return fmt.Errorf("%s %s: Run is nil", t.Agent, t.Event)
}

// Package route holds the code every portable hook package shares: how a
// portable hook is invoked for each native event it handles. A portable event
// package lists one Route per native event and aliases its Hook to Hook or
// ObserveHook, so the type switch over native events and the Hook type itself
// are written once, not copied per event.
package route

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

// Route maps one native event type to a portable event E and the portable
// result R back to that native event's output. The zero Route handles nothing.
type Route[E, R any] struct {
	target hookkit.Target
	// invoke runs run when ev is this route's native event. handled is false
	// when ev has another type.
	invoke func(ctx context.Context, env module.Env, ev hookkit.Event, run Run[E, R]) (out hookkit.Output, handled bool, err error)
}

// Emit returns the Route of the native event N whose agent reads a response.
// toEvent maps the decoded event to the portable one; a nil result means the
// portable event does not cover this payload, so the hook has no opinion and
// Run is not called. toOutput maps a non-nil portable result to N's native
// output, or fails when the result cannot be represented.
func Emit[N module.TargetEvent, E, R any, O hookkit.Output](toEvent func(N) *E, toOutput func(*R) (O, error)) Route[E, R] {
	return Route[E, R]{
		target: targetOf[N](),
		invoke: func(ctx context.Context, env module.Env, ev hookkit.Event, run Run[E, R]) (hookkit.Output, bool, error) {
			native, ok := ev.(N)
			if !ok {
				return nil, false, nil
			}
			if run == nil {
				t := targetOf[N]()
				return nil, true, fmt.Errorf("%s %s: Run is nil", t.Agent, t.Event)
			}
			e := toEvent(native)
			if e == nil {
				return nil, true, nil
			}
			res, err := run(ctx, env, *e)
			if err != nil || res == nil {
				return nil, true, err
			}
			out, err := toOutput(res)
			if err != nil {
				return nil, true, err
			}
			// out is an interface or pointer type per the hookkit.Output
			// contract, so comparing with its zero value finds "no output".
			var zero O
			if any(out) == any(zero) {
				return nil, true, nil
			}
			return out, true, nil
		},
	}
}

// Observe returns the Route of the native event N whose agent reads no
// response, or whose response the portable result cannot influence: Run's
// result is dropped and the Output is always nil. The portable event type E
// and the result type R of the hook come from the package's routes slice.
func Observe[R any, N module.TargetEvent, E any](toEvent func(N) *E) Route[E, R] {
	return Emit(toEvent, func(*R) (hookkit.Output, error) { return nil, nil })
}

// Targets returns the Target of every route, in order.
func Targets[E, R any](routes []Route[E, R]) []hookkit.Target {
	targets := make([]hookkit.Target, len(routes))
	for i, r := range routes {
		targets[i] = r.target
	}
	return targets
}

// Invoke runs run for ev through the route of ev's native type and returns
// the native output, nil when the hook has no opinion. It fails when no route
// handles ev's type, when run is nil, or with the error of run or of mapping
// the result, which it wraps with the hook's name.
func Invoke[E, R any](ctx context.Context, env module.Env, name string, routes []Route[E, R], run Run[E, R], ev hookkit.Event) (hookkit.Output, error) {
	for _, r := range routes {
		if r.invoke == nil {
			continue
		}
		if out, handled, err := r.invoke(ctx, env, ev, run); handled {
			if err != nil {
				return nil, fmt.Errorf("hook %q: %w", name, err)
			}
			return out, nil
		}
	}
	return nil, fmt.Errorf("hook %q: no route for event %T", name, ev)
}

// InvokeObserve is Invoke for a hook whose Run only observes.
func InvokeObserve[E any](ctx context.Context, env module.Env, name string, routes []Route[E, None], run func(ctx context.Context, env module.Env, e E) error, ev hookkit.Event) (hookkit.Output, error) {
	var wrapped Run[E, None]
	if run != nil {
		wrapped = func(ctx context.Context, env module.Env, e E) (*None, error) {
			return nil, run(ctx, env, e)
		}
	}
	return Invoke(ctx, env, name, routes, wrapped, ev)
}

func targetOf[N module.TargetEvent]() hookkit.Target {
	var zero N
	return zero.Target()
}

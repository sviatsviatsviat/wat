package common

import (
	"context"
	"fmt"
)

// ResultHook is the hook of a native event whose handler may answer the agent.
// It is instantiated with a native event package's Event and Output, so every
// such hook has the same fields and the same behavior.
//
// O must be an interface type or a pointer type: Invoke detects "no opinion"
// by comparing the result with the zero value of O, which would panic on a
// non-comparable struct.
type ResultHook[E Event, O Output] struct {
	// Run handles one decoded event. env gives access to the repository and
	// the settings of the hook's module. The zero value of O (nil) means the
	// hook has no opinion; a non-nil error means the hook failed and its
	// output is ignored. Run must be non-nil.
	Run func(ctx context.Context, env Env, e E) (O, error)
}

// Targets returns the single native event of E.
func (ResultHook[E, O]) Targets() []Target { return targetsOf[E]() }

// Invoke calls h.Run with ev, which must be an E as decoded by the Decode of
// E's Target. It returns an error when ev is not an E or h.Run is nil. A nil O
// from Run, including a nil pointer, becomes a nil Output, never a
// non-nil interface that holds a nil value; an error from Run returns a nil
// Output with that error.
func (h ResultHook[E, O]) Invoke(ctx context.Context, env Env, _ Target, ev Event) (Output, error) {
	e, err := invocationEvent[E](ev, h.Run != nil)
	if err != nil {
		return nil, err
	}
	out, err := h.Run(ctx, env, e)
	if err != nil {
		return nil, err
	}
	var zero O
	if any(out) == any(zero) {
		return nil, nil
	}
	return out, nil
}

func targetsOf[E Event]() []Target {
	var zero E
	return []Target{zero.Target()}
}

func invocationEvent[E Event](ev Event, hasRun bool) (E, error) {
	e, ok := ev.(E)
	if !ok {
		var zero E
		t := zero.Target()
		return e, fmt.Errorf("%s %s hook: got event %T, want %T", t.Agent, t.Event, ev, zero)
	}
	if !hasRun {
		var zero E
		t := zero.Target()
		return e, fmt.Errorf("%s %s hook: Run is nil", t.Agent, t.Event)
	}
	return e, nil
}

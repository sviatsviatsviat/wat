package common

import (
	"context"
	"fmt"
)

// ResultHook is the hook of a native event that may answer the agent.
//
// O must be an interface or pointer type, or detecting "no opinion" panics on
// a non-comparable struct.
type ResultHook[E Event, O Output] struct {
	// Run handles one decoded event and must be non-nil. A nil O means no
	// opinion; with an error the output is ignored.
	Run func(ctx context.Context, env Env, e E) (O, error)
}

// Targets returns the single native event of E.
func (ResultHook[E, O]) Targets() []Target { return targetsOf[E]() }

// Invoke calls h.Run, erroring when ev is not an E or Run is nil. A nil O,
// even a nil pointer, becomes a nil Output.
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

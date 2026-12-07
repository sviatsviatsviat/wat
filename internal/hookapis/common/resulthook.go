package common

import "context"

// ResultHook is the hook of a native event whose handler may answer the agent.
// Native event packages instantiate it as `type Hook = common.ResultHook[Event,
// Output]`, so every such hook has the same fields and the same behavior.
//
// O must be an interface type or a pointer type: Invoke detects "no opinion"
// by comparing the result with the zero value of O, which would panic on a
// non-comparable struct.
type ResultHook[E TargetEvent, O Output] struct {
	// Run handles one decoded event. env gives access to the repository and
	// the checks of the hook's module. The zero value of O (nil) means the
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

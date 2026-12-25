package hooks

import (
	"context"
	"fmt"
)

// Hook handles one event of an agent. NewHook builds it.
type Hook struct {
	// Target is the event the hook handles.
	Target Target
	// Run handles ev, an event of Target. A nil response means no opinion; on
	// error, including a wrong event type, the response is nil.
	Run func(ctx context.Context, ev any) (any, error)
}

// NewHook returns the hook of target for events E and responses O. A nil O is
// no opinion, and a nil run fails. O must be an interface or pointer.
func NewHook[E, O any](target Target, run func(ctx context.Context, e E) (O, error)) Hook {
	return Hook{Target: target, Run: func(ctx context.Context, ev any) (any, error) {
		e, ok := ev.(E)
		if !ok {
			return nil, fmt.Errorf("%s %s hook: got event %T, want %T", target.Agent, target.Event, ev, e)
		}
		if run == nil {
			return nil, fmt.Errorf("%s %s hook: Run is nil", target.Agent, target.Event)
		}
		out, err := run(ctx, e)
		if err != nil {
			return nil, err
		}
		var zero O
		if any(out) == any(zero) {
			return nil, nil
		}
		return out, nil
	}}
}

package common

import (
	"context"
	"fmt"
)

// Env is what a running hook gets: the repository it guards. Settings are not
// part of it; the module binds them when building the hook.
type Env struct {
	// Root is the absolute path of the directory wat runs in.
	Root string
}

// Hook handles one event, an agent's or a portable one. NewHook builds it.
type Hook struct {
	// Target is the event the hook handles.
	Target Target
	// Run handles ev, an event of Target. A nil response means no opinion; on
	// error, including a wrong event type, the response is nil.
	Run func(ctx context.Context, env Env, ev any) (any, error)
}

// NewHook returns the hook of target for events E and responses O. A nil O is
// no opinion, and a nil run fails. O must be an interface or pointer.
func NewHook[E, O any](target Target, run func(ctx context.Context, env Env, e E) (O, error)) Hook {
	return Hook{Target: target, Run: func(ctx context.Context, env Env, ev any) (any, error) {
		e, ok := ev.(E)
		if !ok {
			return nil, fmt.Errorf("%s %s hook: got event %T, want %T", target.Agent, target.Event, ev, e)
		}
		if run == nil {
			return nil, fmt.Errorf("%s %s hook: Run is nil", target.Agent, target.Event)
		}
		out, err := run(ctx, env, e)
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

// Adapter makes the hooks of agent To that run a hook of agent From.
type Adapter struct {
	// From is the Target.Agent of the hooks that Adapt takes; it is never
	// called with another.
	From string
	// To is the Target.Agent of the hooks that Adapt returns.
	To string
	// Adapt returns the hooks of To that run h, none when To does not support
	// it.
	Adapt func(h Hook) []Hook
}

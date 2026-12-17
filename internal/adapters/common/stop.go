package common

import (
	"github.com/sviatsviatsviat/wat/internal/agents/portable/stop"
	"github.com/sviatsviatsviat/wat/internal/core/adapters"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// NativeFollowUp converts a non-nil portable result using the agent's native
// follow-up builder. An empty follow-up has no opinion: it builds nothing.
func NativeFollowUp[O any](build func(string) O) func(*stop.Result) (O, error) {
	return func(r *stop.Result) (O, error) {
		var zero O
		if r.FollowUp == "" {
			return zero, nil
		}
		return build(r.FollowUp), nil
	}
}

// NativeHook binds the event mapping and the agent's native follow-up builder
// for the native hook of target, which decodes into N.
func NativeHook[N, E any, O any](target hooks.Target, toEvent func(N) *E, build func(string) O) func(hooks.Hook) []hooks.Hook {
	return adapters.Emitting(target, toEvent, NativeFollowUp(build))
}

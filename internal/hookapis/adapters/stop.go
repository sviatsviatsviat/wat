package adapters

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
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
func NativeHook[N, E any, O any](target common.Target, toEvent func(N) *E, build func(string) O) func(common.Hook) []common.Hook {
	return Emitting(target, toEvent, NativeFollowUp(build))
}

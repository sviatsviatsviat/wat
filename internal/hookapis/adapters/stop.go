package adapters

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
)

// NativeFollowUp converts a non-nil portable result using the agent's native
// follow-up builder.
func NativeFollowUp[O common.Output](build func(string) O) func(*stop.Result) (O, error) {
	return func(r *stop.Result) (O, error) { return build(r.FollowUp), nil }
}

// NativeHook binds the event mapping and the agent's native follow-up builder.
func NativeHook[N, E common.Event, O common.Output](toEvent func(N) *E, build func(string) O) func(common.Hook) []common.Hook {
	return Emitting(toEvent, NativeFollowUp(build))
}

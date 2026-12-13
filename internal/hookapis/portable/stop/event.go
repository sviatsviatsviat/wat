package stop

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/adapt"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
)

// Event is the normalized view of the main agent finishing a turn. Not every
// agent supplies every detail, so nil-check Turn and Subagent.
type Event struct {
	model.Envelope
	Turn     *model.TurnEnd
	Subagent *model.Subagent
}

// FromTurn builds the Stop event of the main agent finishing a turn, with the
// turn details the agent reports and no subagent.
func FromTurn(env model.Envelope, turn model.TurnEnd) *Event {
	return &Event{Envelope: env, Turn: &turn}
}

// Target returns the portable target of the event, which no agent sends.
func (Event) Target() common.Target {
	return common.Target{Agent: model.Dialect, Event: "Stop"}
}

// NativeFollowUp converts a non-nil portable result using the agent's native
// follow-up builder.
func NativeFollowUp[O common.Output](build func(string) O) func(*Result) (O, error) {
	return func(r *Result) (O, error) { return build(r.FollowUp), nil }
}

// NativeHook binds the event mapping and the agent's native follow-up builder.
func NativeHook[N, E common.Event, O common.Output](toEvent func(N) *E, build func(string) O) func(common.Hook) []common.Hook {
	return adapt.Emitting(toEvent, NativeFollowUp(build))
}

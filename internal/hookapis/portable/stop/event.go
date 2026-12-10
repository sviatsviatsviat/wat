package stop

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/adapt"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
)

// Event is the normalized view of the main agent finishing a turn, as every agent that reports it
// supplies it.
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

// Result is what a Stop or SubagentStop hook tells the agent. A nil *Result
// means no opinion and writes nothing. Build one with FollowUp.
type Result struct {
	// FollowUp is the instruction that blocks completion and makes the agent
	// continue. Empty asks for nothing.
	FollowUp string
}

// NativeFollowUp converts a non-nil portable result using the agent's native
// follow-up builder.
func NativeFollowUp[O common.Output](build func(string) O) func(*Result) (O, error) {
	return func(r *Result) (O, error) { return build(r.FollowUp), nil }
}

// NativeHook binds the event mapping and the agent's native follow-up builder.
func NativeHook[N common.Event, O common.Output](toEvent func(N) *Event, build func(string) O) func(Run) common.Hook {
	return adapt.Emitting(toEvent, NativeFollowUp(build))
}

// Run handles one Event of the portable stop event. A nil Result means the
// hook has no opinion and a non-nil error means it failed.
type Run = adapt.Run[Event, Result]

// Hook is the module hook of the portable Stop event. A module adds it
// with modules.Registry.AddHook, which resolves it, with the manifest of
// each agent, to the native hooks of every agent that supports the event, so
// the Hook has no Targets of its own and its Invoke fails. A nil Run makes
// the resolved hooks fail when invoked.
type Hook struct {
	adapt.Unresolved
	// Run handles the normalized event. A nil Run fails when a resolved hook is invoked.
	Run Run
}

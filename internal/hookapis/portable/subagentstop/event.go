package subagentstop

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/adapt"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
)

// Event is the normalized view of a subagent finishing, as every agent that reports it
// supplies it. It is the same type as the Event of a Stop hook.
type Event = stop.Event

// Run handles one Event of the portable SubagentStop event, the same as the Run
// of a Stop hook.
type Run = stop.Run

// Hook is the module hook of the portable SubagentStop event. A module lists it in
// Module.Hooks and wat resolves it, with the manifest of each agent, to the
// native hooks of every agent that supports the event, so the Hook has no
// Targets of its own and its Invoke fails. A nil Run makes the resolved hooks
// fail when invoked.
type Hook struct {
	adapt.Unresolved
	// Run handles the normalized event. A nil Run fails when a resolved hook is invoked.
	Run Run
}

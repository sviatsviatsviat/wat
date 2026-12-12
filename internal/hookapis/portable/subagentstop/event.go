package subagentstop

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/adapt"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
)

// Run handles one Event of the portable SubagentStop event, the same as the Run
// of a Stop hook.
type Run = stop.Run

// Hook is the portable SubagentStop hook. modules.Registry.AddHook resolves it
// to each agent's native hooks, so its own Invoke fails.
type Hook struct {
	adapt.Unresolved
	// Run handles the normalized event. A nil Run fails when a resolved hook is invoked.
	Run Run
}

package subagentstop

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/hookkit"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable/adapt"
	"github.com/sviatsviatsviat/wat/internal/portable/stop"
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
	// Run handles each Event the agents report.
	Run Run
}

var _ module.PortableHook = Hook{}

// Targets returns no targets: the agents' manifests supply them.
func (Hook) Targets() []hookkit.Target { return nil }

// Invoke always fails, because wat invokes only the resolved native hooks.
func (Hook) Invoke(context.Context, module.Env, hookkit.Target, hookkit.Event) (hookkit.Output, error) {
	return nil, adapt.ErrUnresolved("SubagentStop")
}

// PortableEvent returns "SubagentStop".
func (Hook) PortableEvent() string { return "SubagentStop" }

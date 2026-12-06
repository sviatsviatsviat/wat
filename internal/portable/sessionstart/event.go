package sessionstart

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/hookkit"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable/adapt"
	"github.com/sviatsviatsviat/wat/internal/portable/model"
)

// Event is the normalized view of a session starting, as every agent that reports it
// supplies it.
type Event struct {
	model.Envelope
	Life *model.Lifecycle
}

// Result is what a SessionStart hook tells the agent. A nil *Result means no
// opinion and writes nothing. Build one with Context.
type Result struct {
	// Context is text injected into the session's context. Empty injects
	// nothing.
	Context string
}

// Run handles one Event of the portable sessionstart event. A nil Result means the
// hook has no opinion and a non-nil error means it failed.
type Run = adapt.Run[Event, Result]

// Hook is the module hook of the portable SessionStart event. A module lists it in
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
	return nil, adapt.ErrUnresolved("SessionStart")
}

// PortableEvent returns "SessionStart".
func (Hook) PortableEvent() string { return "SessionStart" }

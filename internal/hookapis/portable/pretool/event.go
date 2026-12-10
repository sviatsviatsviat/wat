package pretool

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/adapt"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
)

// Event is the normalized view of a tool call about to run, as every agent
// that reports it supplies it.
type Event struct {
	model.Envelope
	Tool *model.ToolCall
}

// Run handles one Event of the portable pretool event. A nil Result means the
// hook has no opinion and a non-nil error means it failed.
type Run = adapt.Run[Event, Result]

// Hook is the module hook of the portable PreTool event. A module adds it
// with modules.Registry.AddHook, which resolves it, with the manifest of
// each agent, to the native hooks of every agent that supports the event, so
// the Hook has no Targets of its own and its Invoke fails. A nil Run makes
// the resolved hooks fail when invoked.
type Hook struct {
	adapt.Unresolved
	// Run handles the normalized event. A nil Run fails when a resolved hook is invoked.
	Run Run
}

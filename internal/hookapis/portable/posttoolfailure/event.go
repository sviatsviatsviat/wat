package posttoolfailure

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/adapt"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
)

// Event is the normalized view of a tool call failing, as every agent that reports it
// supplies it.
type Event model.ToolOutcome

// Result holds recovery guidance after a tool failure. Cursor discards it.
// A nil *Result means no opinion and writes nothing. Build one with Context.
type Result = adapt.ContextResult

// Run handles one Event of the portable posttoolfailure event. A nil Result means the
// hook has no opinion and a non-nil error means it failed.
type Run = adapt.Run[Event, Result]

// Hook is the module hook of the portable PostToolFailure event. A module lists it in
// Module.Hooks and wat resolves it, with the manifest of each agent, to the
// native hooks of every agent that supports the event, so the Hook has no
// Targets of its own and its Invoke fails. A nil Run makes the resolved hooks
// fail when invoked.
type Hook struct {
	adapt.Unresolved
	// Run handles the normalized event. A nil Run fails when a resolved hook is invoked.
	Run Run
}

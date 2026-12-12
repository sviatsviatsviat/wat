package pretool

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/adapt"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
)

// Event is the normalized view of a tool call about to run, as every agent
// that reports it supplies it. Not every agent supplies every detail, so
// nil-check Tool.
type Event struct {
	model.Envelope
	Tool *model.ToolCall
}

// Run handles one Event of the portable pretool event. A nil Result means the
// hook has no opinion and a non-nil error means it failed.
type Run = adapt.Run[Event, Result]

// Hook is the portable PreTool hook. modules.Registry.AddHook resolves it to
// each agent's native hooks, so its own Invoke fails.
type Hook struct {
	adapt.Unresolved
	// Run handles the normalized event. A nil Run fails when a resolved hook is invoked.
	Run Run
}

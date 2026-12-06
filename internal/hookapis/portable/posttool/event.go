package posttool

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/adapt"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
)

// Event is the normalized view of a finished tool call, as every agent that
// reports it supplies it.
type Event model.ToolOutcome

// Result is what a PostTool hook tells the agent about a finished tool call.
// A nil *Result means no opinion and writes nothing. Build one with Context.
type Result struct {
	// Context is text injected into the model's context. Empty injects
	// nothing.
	Context string
	// UpdatedOutput, when non-empty, replaces the tool's output as the model
	// sees it. Cursor honors it only for MCP tools on postToolUse.
	UpdatedOutput string
}

// WithUpdatedOutput returns a copy of r that replaces the tool's output with
// output; r is not modified. An empty output keeps the original. r must not be
// nil.
func (r *Result) WithUpdatedOutput(output string) *Result {
	c := *r
	c.UpdatedOutput = output
	return &c
}

// Run handles one Event of the portable posttool event. A nil Result means the
// hook has no opinion and a non-nil error means it failed.
type Run = adapt.Run[Event, Result]

// Hook is the module hook of the portable PostTool event. A module lists it in
// Module.Hooks and wat resolves it, with the manifest of each agent, to the
// native hooks of every agent that supports the event, so the Hook has no
// Targets of its own and its Invoke fails. A nil Run makes the resolved hooks
// fail when invoked.
type Hook struct {
	adapt.Unresolved
	// Run handles the normalized event. A nil Run fails when a resolved hook is invoked.
	Run Run
}

package pretool

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/hookkit"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable/adapt"
	"github.com/sviatsviatsviat/wat/internal/portable/model"
)

// Event is the normalized view of a tool call about to run, as every agent
// that reports it supplies it.
type Event struct {
	model.Envelope
	Tool *model.ToolCall
}

// Result is what a PreTool hook tells the agent about a tool call. A nil
// *Result means no opinion and writes nothing. Build one with Allow, Deny or
// Ask: a Result whose Decision is empty or unknown makes Hook.Invoke fail.
type Result struct {
	// Decision is the verdict on the tool call.
	Decision Decision
	// Reason is the agent-facing explanation of a DecisionDeny or DecisionAsk.
	// It is ignored for DecisionAllow.
	Reason string
	// UpdatedInput, when non-nil, replaces the tool's arguments. Cursor
	// documents it for preToolUse only. The map is passed on as is and is
	// never modified.
	UpdatedInput map[string]any
}

// WithUpdatedInput returns a copy of r that replaces the tool's arguments with
// input; r is not modified. A nil input keeps the original arguments. r must
// not be nil.
func (r *Result) WithUpdatedInput(input map[string]any) *Result {
	c := *r
	c.UpdatedInput = input
	return &c
}

// Decision is the verdict of a PreTool hook on the tool call. The zero value
// is not a verdict.
type Decision string

const (
	// DecisionAllow lets the tool call run without asking the user.
	DecisionAllow Decision = "allow"
	// DecisionDeny blocks the tool call and tells the agent why.
	DecisionDeny Decision = "deny"
	// DecisionAsk escalates the tool call to the user where the agent
	// supports it; see the package documentation for the agents that do not.
	DecisionAsk Decision = "ask"
)

// Run handles one Event of the portable pretool event. A nil Result means the
// hook has no opinion and a non-nil error means it failed.
type Run = adapt.Run[Event, Result]

// Hook is the module hook of the portable PreTool event. A module lists it in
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
	return nil, adapt.ErrUnresolved("PreTool")
}

// PortableEvent returns "PreTool".
func (Hook) PortableEvent() string { return "PreTool" }

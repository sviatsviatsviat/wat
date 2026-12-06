package posttool

import (
	"context"

	claudepost "github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/tool/posttooluse"
	copilotpost "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/tool/posttooluse"
	cursorpost "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/posttooluse"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/claude"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/copilot"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/cursor"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/model"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/route"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
	"github.com/sviatsviatsviat/wat/internal/module"
)

// Event is the normalized view of a finished tool call, as every agent that
// reports it supplies it.
type Event = model.PostToolEvent

// routes lists the native events the portable event covers, each with its
// mapping to Event and from Result.
var routes = []route.Route[Event, Result]{
	route.Emit(claude.MapPostToolUse, toClaude),
	route.Emit(copilot.MapPostToolUse, toCopilot),
	route.Emit(cursor.MapPostToolUse, toCursor),
	// afterMCPExecution and afterFileEdit have no documented output.
	route.Observe[Result](cursor.MapAfterMCPExecution),
	route.Observe[Result](cursor.MapAfterFileEdit),
}

func toClaude(r *Result) (claudepost.Output, error) {
	out := claudepost.Context(r.Context)
	if r.UpdatedOutput != "" {
		out = out.WithUpdatedToolOutput(r.UpdatedOutput)
	}
	return out, nil
}

func toCopilot(r *Result) (copilotpost.Output, error) {
	out := copilotpost.Context(r.Context)
	if r.UpdatedOutput != "" {
		out = out.WithModifiedResult(r.UpdatedOutput)
	}
	return out, nil
}

func toCursor(r *Result) (cursorpost.Output, error) {
	out := cursorpost.Context(r.Context)
	if r.UpdatedOutput != "" {
		out = out.WithUpdatedMCPOutput(r.UpdatedOutput)
	}
	return out, nil
}

// Hook is a module hook for the portable PostTool event: Name and Summary identify
// it in its module and Run handles each Event. Run returns a Result, nil for no
// opinion, or an error when the hook failed.
type Hook struct {
	// Name identifies the hook within its module and is the key of its
	// [hooks.<Name>] table in the module's config. It must be non-empty and
	// unique within the module.
	Name string
	// Summary is a one-line description of what the hook does.
	Summary string
	// Run handles one event. env gives access to the repository and the checks
	// of the hook's module. A nil Result means the hook has no opinion; a
	// non-nil error means the hook failed and its Result is ignored. Run must
	// be non-nil.
	Run func(ctx context.Context, env module.Env, e Event) (*Result, error)
}

var _ module.Hook = Hook{}

// HookName returns h.Name.
func (h Hook) HookName() string { return h.Name }

// HookSummary returns h.Summary.
func (h Hook) HookSummary() string { return h.Summary }

// Targets returns the native events of every agent that reports a tool call finishing.
func (Hook) Targets() []hookkit.Target { return route.Targets(routes) }

// Invoke maps ev, which must be an event of one of Targets decoded with that
// Target's Decode, to an Event, calls h.Run and maps its Result to the native
// output of ev's agent. The Output is nil when Run returns a nil Result or
// the agent reads no response to this native event. It returns an error when
// ev has another type, h.Run is nil, h.Run fails or its Result cannot be
// represented.
func (h Hook) Invoke(ctx context.Context, env module.Env, _ hookkit.Target, ev hookkit.Event) (hookkit.Output, error) {
	return route.Invoke(ctx, env, h.Name, routes, h.Run, ev)
}

package pretool

import (
	"context"
	"fmt"

	claudepre "github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/tool/pretooluse"
	copilotpre "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/tool/pretooluse"
	cursormcp "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/beforemcpexecution"
	cursorread "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/beforereadfile"
	cursorshell "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/beforeshellexecution"
	cursorpre "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/claude"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/copilot"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/cursor"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/model"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/route"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
	"github.com/sviatsviatsviat/wat/internal/module"
)

// Event is the normalized view of a tool call about to run, as every agent
// that reports it supplies it.
type Event = model.PreToolEvent

// routes lists the native events the portable event covers, each with its
// mapping to Event and from Result.
var routes = []route.Route[Event, Result]{
	route.Emit(claude.MapPreToolUse, verdict(claudepre.Allow, claudepre.Deny, claudepre.Ask, claudepre.Output.WithUpdatedInput)),
	route.Emit(copilot.MapPreToolUse, verdict(copilotpre.Allow, copilotpre.Deny, copilotpre.Ask, copilotpre.Output.WithModifiedArgs)),
	route.Emit(cursor.MapPreToolUse, verdict(cursorpre.Allow, cursorpre.Deny, cursorpre.Ask, cursorpre.Output.WithUpdatedInput)),
	route.Emit(cursor.MapBeforeShellExecution, verdict(cursorshell.Allow, cursorshell.Deny, cursorshell.Ask, cursorshell.Output.WithUpdatedInput)),
	route.Emit(cursor.MapBeforeMCPExecution, verdict(cursormcp.Allow, cursormcp.Deny, cursormcp.Ask, cursormcp.Output.WithUpdatedInput)),
	// beforeReadFile has no ask value, so Ask is encoded as a denial.
	route.Emit(cursor.MapBeforeReadFile, verdict(cursorread.Allow, cursorread.Deny, cursorread.SoftDeny, cursorread.Output.WithUpdatedInput)),
}

// verdict returns the mapping of a Result to the native output O of one event,
// given that event package's builders.
func verdict[O hookkit.Output](allow func() O, deny, ask func(string) O, withInput func(O, map[string]any) O) func(*Result) (O, error) {
	return func(r *Result) (O, error) {
		var out O
		switch r.Decision {
		case DecisionAllow:
			out = allow()
		case DecisionDeny:
			out = deny(r.Reason)
		case DecisionAsk:
			out = ask(r.Reason)
		default:
			return out, fmt.Errorf("pretool: invalid decision %q: build the Result with Allow, Deny or Ask", r.Decision)
		}
		if r.UpdatedInput != nil {
			out = withInput(out, r.UpdatedInput)
		}
		return out, nil
	}
}

// Hook is a module hook for the portable PreTool event: Name and Summary identify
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

// Targets returns the native events of every agent that reports a tool call about to run.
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

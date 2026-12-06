package pretool

import (
	"fmt"

	claudepre "github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/tool/pretooluse"
	copilotpre "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/tool/pretooluse"
	cursormcp "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/beforemcpexecution"
	cursorread "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/beforereadfile"
	cursorshell "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/beforeshellexecution"
	cursorpre "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/claude"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/copilot"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/cursor"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/model"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/route"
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

// Hook is a module hook for the portable PreTool event, see [route.Hook].
type Hook = route.Hook[Event, Result, routeSet]

// routeSet supplies routes to Hook.
type routeSet struct{}

// Routes returns the routes of the portable event.
func (routeSet) Routes() []route.Route[Event, Result] { return routes }

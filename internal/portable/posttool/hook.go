package posttool

import (
	claudepost "github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/tool/posttooluse"
	copilotpost "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/tool/posttooluse"
	cursorpost "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/posttooluse"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/claude"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/copilot"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/cursor"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/model"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/route"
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

// Hook is a module hook for the portable PostTool event, see [route.Hook].
type Hook = route.Hook[Event, Result, routeSet]

// routeSet supplies routes to Hook.
type routeSet struct{}

// Routes returns the routes of the portable event.
func (routeSet) Routes() []route.Route[Event, Result] { return routes }

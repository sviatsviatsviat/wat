package posttoolfailure

import (
	claudefail "github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/tool/posttoolusefailure"
	copilotfail "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/tool/posttoolusefailure"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/claude"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/copilot"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/cursor"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/model"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/route"
)

// Event is the normalized view of a tool call failing, as every agent that reports it
// supplies it.
type Event = model.PostToolFailureEvent

// routes lists the native events the portable event covers, each with its
// mapping to Event and from Result.
var routes = []route.Route[Event, Result]{
	route.Emit(claude.MapPostToolUseFailure, func(r *Result) (claudefail.Output, error) { return claudefail.Context(r.Context), nil }),
	route.Emit(copilot.MapPostToolUseFailure, func(r *Result) (copilotfail.Output, error) { return copilotfail.Context(r.Context), nil }),
	// Cursor's postToolUseFailure has no documented output, so the result is dropped.
	route.Observe[Result](cursor.MapPostToolUseFailure),
}

// Hook is a module hook for the portable PostToolFailure event, see [route.Hook].
type Hook = route.Hook[Event, Result, routeSet]

// routeSet supplies routes to Hook.
type routeSet struct{}

// Routes returns the routes of the portable event.
func (routeSet) Routes() []route.Route[Event, Result] { return routes }

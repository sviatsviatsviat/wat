package sessionstart

import (
	claudestart "github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/session/sessionstart"
	copilotstart "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/session/sessionstart"
	cursorstart "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/session/sessionstart"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/claude"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/copilot"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/cursor"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/model"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/route"
)

// Event is the normalized view of a session starting, as every agent that reports it
// supplies it.
type Event = model.SessionStartEvent

// routes lists the native events the portable event covers, each with its
// mapping to Event and from Result.
var routes = []route.Route[Event, Result]{
	route.Emit(claude.MapSessionStart, func(r *Result) (claudestart.Output, error) { return claudestart.Context(r.Context), nil }),
	route.Emit(copilot.MapSessionStart, func(r *Result) (copilotstart.Output, error) { return copilotstart.Context(r.Context), nil }),
	route.Emit(cursor.MapSessionStart, func(r *Result) (cursorstart.Output, error) { return cursorstart.Context(r.Context), nil }),
}

// Hook is a module hook for the portable SessionStart event, see [route.Hook].
type Hook = route.Hook[Event, Result, routeSet]

// routeSet supplies routes to Hook.
type routeSet struct{}

// Routes returns the routes of the portable event.
func (routeSet) Routes() []route.Route[Event, Result] { return routes }

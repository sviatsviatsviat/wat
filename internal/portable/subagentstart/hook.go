package subagentstart

import (
	"github.com/sviatsviatsviat/wat/internal/portable/internal/claude"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/copilot"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/cursor"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/model"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/route"
)

// Event is the normalized view of a subagent starting, as every agent that reports it
// supplies it.
type Event = model.SubagentStartEvent

// Hook is a module hook for the portable SubagentStart event, see [route.Hook].
type Hook = route.ObserveHook[Event, routeSet]

// routes lists the native events the portable event covers.
var routes = []route.Route[Event, route.None]{
	route.Observe[route.None](claude.MapSubagentStart),
	route.Observe[route.None](copilot.MapSubagentStart),
	route.Observe[route.None](cursor.MapSubagentStart),
}

// routeSet supplies routes to Hook.
type routeSet struct{}

// Routes returns the routes of the portable event.
func (routeSet) Routes() []route.Route[Event, route.None] { return routes }

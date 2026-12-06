package sessionend

import (
	"github.com/sviatsviatsviat/wat/internal/portable/internal/claude"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/copilot"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/cursor"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/model"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/route"
)

// Event is the normalized view of a session ending, as every agent that reports it
// supplies it.
type Event = model.SessionEndEvent

// Hook is a module hook for the portable SessionEnd event, see [route.Hook].
type Hook = route.ObserveHook[Event, routeSet]

// routes lists the native events the portable event covers.
var routes = []route.Route[Event, route.None]{
	route.Observe[route.None](claude.MapSessionEnd),
	route.Observe[route.None](copilot.MapSessionEnd),
	route.Observe[route.None](cursor.MapSessionEnd),
}

// routeSet supplies routes to Hook.
type routeSet struct{}

// Routes returns the routes of the portable event.
func (routeSet) Routes() []route.Route[Event, route.None] { return routes }

package userprompt

import (
	"github.com/sviatsviatsviat/wat/internal/portable/internal/claude"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/copilot"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/cursor"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/model"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/route"
)

// Event is the normalized view of the user submitting a prompt, as every agent that reports it
// supplies it.
type Event = model.UserPromptEvent

// Hook is a module hook for the portable UserPrompt event, see [route.Hook].
type Hook = route.ObserveHook[Event, routeSet]

// routes lists the native events the portable event covers.
var routes = []route.Route[Event, route.None]{
	route.Observe[route.None](claude.MapUserPromptSubmit),
	route.Observe[route.None](copilot.MapUserPromptSubmitted),
	route.Observe[route.None](cursor.MapBeforeSubmitPrompt),
}

// routeSet supplies routes to Hook.
type routeSet struct{}

// Routes returns the routes of the portable event.
func (routeSet) Routes() []route.Route[Event, route.None] { return routes }

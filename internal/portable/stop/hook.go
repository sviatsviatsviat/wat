package stop

import (
	claudestop "github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/stop/stopevent"
	copilotstop "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/agent/agentstop"
	cursorstop "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/agent/stopevent"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/claude"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/copilot"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/cursor"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/model"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/route"
)

// Event is the normalized view of the main agent finishing a turn, as every agent that reports it
// supplies it.
type Event = model.StopEvent

// routes lists the native events the portable event covers, each with its
// mapping to Event and from Result.
var routes = []route.Route[Event, Result]{
	route.Emit(claude.MapStop, func(r *Result) (claudestop.Output, error) { return claudestop.FollowUp(r.FollowUp), nil }),
	route.Emit(mainAgentStop, func(r *Result) (copilotstop.Output, error) { return copilotstop.FollowUp(r.FollowUp), nil }),
	route.Emit(cursor.MapStop, func(r *Result) (cursorstop.Output, error) { return cursorstop.FollowUp(r.FollowUp), nil }),
}

// Hook is a module hook for the portable Stop event, see [route.Hook].
type Hook = route.Hook[Event, Result, routeSet]

// routeSet supplies routes to Hook.
type routeSet struct{}

// Routes returns the routes of the portable event.
func (routeSet) Routes() []route.Route[Event, Result] { return routes }

// mainAgentStop maps a Copilot Stop to an Event, or to nil when the payload is
// scoped to a subagent, which the subagentstop package handles.
func mainAgentStop(e copilotstop.Event) *Event {
	if e.IsSubagent() {
		return nil
	}
	return copilot.MapAgentStop(e)
}

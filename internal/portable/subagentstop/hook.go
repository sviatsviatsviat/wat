package subagentstop

import (
	claudesub "github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/agent/subagentstop"
	copilotstop "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/agent/agentstop"
	copilotsub "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/agent/subagentstop"
	cursorsub "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/claude"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/copilot"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/cursor"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/model"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/route"
)

// Event is the normalized view of a subagent finishing, as every agent that reports it
// supplies it.
type Event = model.StopEvent

// routes lists the native events the portable event covers, each with its
// mapping to Event and from Result.
var routes = []route.Route[Event, Result]{
	route.Emit(claude.MapSubagentStop, func(r *Result) (claudesub.Output, error) { return claudesub.FollowUp(r.FollowUp), nil }),
	route.Emit(copilot.MapSubagentStop, func(r *Result) (copilotsub.Output, error) { return copilotsub.FollowUp(r.FollowUp), nil }),
	route.Emit(subagentAgentStop, func(r *Result) (copilotstop.Output, error) { return copilotstop.FollowUp(r.FollowUp), nil }),
	route.Emit(cursor.MapSubagentStop, func(r *Result) (cursorsub.Output, error) { return cursorsub.FollowUp(r.FollowUp), nil }),
}

// Hook is a module hook for the portable SubagentStop event, see [route.Hook].
type Hook = route.Hook[Event, Result, routeSet]

// routeSet supplies routes to Hook.
type routeSet struct{}

// Routes returns the routes of the portable event.
func (routeSet) Routes() []route.Route[Event, Result] { return routes }

// subagentAgentStop maps a Copilot Stop to an Event when the payload is scoped
// to a subagent, or to nil otherwise, which the stop package handles.
func subagentAgentStop(e copilotstop.Event) *Event {
	if !e.IsSubagent() {
		return nil
	}
	return copilot.MapAgentStopAsSubagent(e)
}

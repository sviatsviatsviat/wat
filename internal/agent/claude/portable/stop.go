package portable

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/stop/stopevent"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable/adapt"
	"github.com/sviatsviatsviat/wat/internal/portable/model"
	portablestop "github.com/sviatsviatsviat/wat/internal/portable/stop"
)

// MapStop returns the portable event for the native Stop event e, never nil.
func MapStop(e stopevent.Event) *portablestop.Event {
	return &portablestop.Event{
		Envelope: envelope(e.Envelope, e.EventName()),
		Turn:     &model.TurnEnd{StopHookActive: e.StopHookActive, LastAssistantMessage: e.LastAssistantMessage},
	}
}

// MapSubagentStop returns the portable event for the native SubagentStop event e, never nil.
func MapSubagentStop(e subagentstop.Event) *portablestop.Event {
	return &portablestop.Event{
		Envelope: envelope(e.Envelope, e.EventName()),
		Subagent: &model.Subagent{ID: e.AgentID, Type: e.AgentType, Summary: e.LastAssistantMessage},
		Turn:     &model.TurnEnd{StopHookActive: e.StopHookActive, LastAssistantMessage: e.LastAssistantMessage},
	}
}

// StopOutput maps a portable Stop result to the native Stop output.
func StopOutput(r *portablestop.Result) (stopevent.Output, error) {
	return stopevent.FollowUp(r.FollowUp), nil
}

// SubagentStopOutput maps a portable SubagentStop result to the native
// SubagentStop output.
func SubagentStopOutput(r *portablestop.Result) (subagentstop.Output, error) {
	return subagentstop.FollowUp(r.FollowUp), nil
}

// Stop returns the hook of the portable Stop event for Claude Code, one native hook per
// native event it covers. A nil run makes every invocation fail.
func Stop(run portablestop.Run) module.Hook {
	return stopevent.Hook{Run: adapt.Emit(MapStop, StopOutput, run)}
}

// SubagentStop returns the hook of the portable SubagentStop event for Claude Code, one native hook per
// native event it covers. A nil run makes every invocation fail.
func SubagentStop(run portablestop.Run) module.Hook {
	return subagentstop.Hook{Run: adapt.Emit(MapSubagentStop, SubagentStopOutput, run)}
}

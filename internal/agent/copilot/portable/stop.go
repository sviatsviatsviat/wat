package portable

import (
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/agent/agentstop"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable/adapt"
	"github.com/sviatsviatsviat/wat/internal/portable/model"
	portablestop "github.com/sviatsviatsviat/wat/internal/portable/stop"
)

// MapAgentStop returns the portable Stop event for the native AgentStop event e,
// or nil when e is scoped to a subagent, which MapAgentStopAsSubagent handles.
func MapAgentStop(e agentstop.Event) *portablestop.Event {
	if e.IsSubagent() {
		return nil
	}
	return &portablestop.Event{
		Envelope: envelope(e.Envelope, e.EventName()),
		Turn: &model.TurnEnd{
			Status:         e.Reason(),
			StopHookActive: e.StopHookActive,
		},
	}
}

// MapAgentStopAsSubagent returns the portable SubagentStop event for the native
// AgentStop event e when it is scoped to a subagent (e.IsSubagent), or nil
// otherwise, which MapAgentStop handles.
func MapAgentStopAsSubagent(e agentstop.Event) *portablestop.Event {
	if !e.IsSubagent() {
		return nil
	}
	typ := e.Name()
	if typ == "" {
		typ = e.DisplayName()
	}
	return &portablestop.Event{
		Envelope: envelope(e.Envelope, e.EventName()),
		Subagent: &model.Subagent{
			Type:   typ,
			Status: e.Reason(),
		},
		Turn: &model.TurnEnd{
			Status:         e.Reason(),
			StopHookActive: e.StopHookActive,
		},
	}
}

// MapSubagentStop returns the portable event for the native SubagentStop event e, never nil.
func MapSubagentStop(e subagentstop.Event) *portablestop.Event {
	return &portablestop.Event{
		Envelope: envelope(e.Envelope, e.EventName()),
		Subagent: &model.Subagent{
			Type:    e.Name(),
			Status:  e.Reason(),
			Summary: e.LastAssistantMessage,
		},
		Turn: &model.TurnEnd{
			Status:               e.Reason(),
			LastAssistantMessage: e.LastAssistantMessage,
		},
	}
}

// AgentStopOutput maps a portable Stop or SubagentStop result to the native Stop
// output, which carries both: the payload says whether it is scoped to a
// subagent.
func AgentStopOutput(r *portablestop.Result) (agentstop.Output, error) {
	return agentstop.FollowUp(r.FollowUp), nil
}

// SubagentStopOutput maps a portable SubagentStop result to the native
// SubagentStop output.
func SubagentStopOutput(r *portablestop.Result) (subagentstop.Output, error) {
	return subagentstop.FollowUp(r.FollowUp), nil
}

// Stop returns the hook of the portable Stop event for GitHub Copilot, one native hook per
// native event it covers. A nil run makes every invocation fail.
func Stop(run portablestop.Run) module.Hook {
	return agentstop.Hook{Run: adapt.Emit(MapAgentStop, AgentStopOutput, run)}
}

// SubagentStop returns the hook of the portable SubagentStop event for GitHub Copilot, one native hook per
// native event it covers. A nil run makes every invocation fail.
func SubagentStop(run portablestop.Run) module.Hook {
	return module.Group{
		subagentstop.Hook{Run: adapt.Emit(MapSubagentStop, SubagentStopOutput, run)},
		agentstop.Hook{Run: adapt.Emit(MapAgentStopAsSubagent, AgentStopOutput, run)},
	}
}

package portable

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/agent/agentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/agent/subagentstart"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/adapt"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	portablestop "github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	portablesubagentstart "github.com/sviatsviatsviat/wat/internal/hookapis/portable/subagentstart"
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

func subagentStop(run portablestop.Run) common.Hook {
	return common.Group{
		subagentstop.Hook{Run: adapt.Emit(MapSubagentStop, portablestop.NativeFollowUp(subagentstop.FollowUp), run)},
		agentstop.Hook{Run: adapt.Emit(MapAgentStopAsSubagent, portablestop.NativeFollowUp(agentstop.FollowUp), run)},
	}
}

// MapSubagentStart returns the portable event for the native SubagentStart event e, never nil.
func MapSubagentStart(e subagentstart.Event) *portablesubagentstart.Event {
	return portablesubagentstart.FromSubagent(envelope(e.Envelope, e.EventName()), model.Subagent{Type: e.Name(), Task: e.DisplayName(), Summary: e.AgentDescription})
}

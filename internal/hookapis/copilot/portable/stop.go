package portable

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/agent/agentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/adapt"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	portablestop "github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
)

func mapAgentStop(e agentstop.Event) *portablestop.Event {
	// mapAgentStopAsSubagent handles the ones scoped to a subagent.
	if e.IsSubagent() {
		return nil
	}
	return portablestop.FromTurn(envelope(e.Envelope, e.EventName()), model.TurnEnd{
		Status:         e.Reason(),
		StopHookActive: e.StopHookActive,
	})
}

func mapAgentStopAsSubagent(e agentstop.Event) *portablestop.Event {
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

func mapSubagentStop(e subagentstop.Event) *portablestop.Event {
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
		subagentstop.Hook{Run: adapt.Emit(mapSubagentStop, portablestop.NativeFollowUp(subagentstop.FollowUp), run)},
		agentstop.Hook{Run: adapt.Emit(mapAgentStopAsSubagent, portablestop.NativeFollowUp(agentstop.FollowUp), run)},
	}
}

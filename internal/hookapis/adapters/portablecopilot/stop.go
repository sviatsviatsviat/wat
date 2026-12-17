package portablecopilot

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/adapters"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/agent/agentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	portablestop "github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	portablesubagentstop "github.com/sviatsviatsviat/wat/internal/hookapis/portable/subagentstop"
)

func mapAgentStop(e agentstop.Event) *portablestop.Event {
	// mapAgentStopAsSubagent handles the ones scoped to a subagent.
	if e.IsSubagent() {
		return nil
	}
	return portablestop.FromTurn(envelope(e.Envelope, agentstop.Target()), model.TurnEnd{
		Status:         e.Reason(),
		StopHookActive: e.StopHookActive,
	})
}

func mapAgentStopAsSubagent(e agentstop.Event) *portablesubagentstop.Event {
	if !e.IsSubagent() {
		return nil
	}
	typ := e.Name()
	if typ == "" {
		typ = e.DisplayName()
	}
	return &portablesubagentstop.Event{Event: portablestop.Event{
		Envelope: envelope(e.Envelope, agentstop.Target()),
		Subagent: &model.Subagent{
			Type:   typ,
			Status: e.Reason(),
		},
		Turn: &model.TurnEnd{
			Status:         e.Reason(),
			StopHookActive: e.StopHookActive,
		},
	}}
}

func mapSubagentStop(e subagentstop.Event) *portablesubagentstop.Event {
	return &portablesubagentstop.Event{Event: portablestop.Event{
		Envelope: envelope(e.Envelope, subagentstop.Target()),
		Subagent: &model.Subagent{
			Type:    e.Name(),
			Status:  e.Reason(),
			Summary: e.LastAssistantMessage,
		},
		Turn: &model.TurnEnd{
			Status:               e.Reason(),
			LastAssistantMessage: e.LastAssistantMessage,
		},
	}}
}

func subagentStop(h common.Hook) []common.Hook {
	return []common.Hook{
		common.NewHook(subagentstop.Target(), adapters.Emit(mapSubagentStop, adapters.NativeFollowUp(subagentstop.FollowUp), h)),
		common.NewHook(agentstop.Target(), adapters.Emit(mapAgentStopAsSubagent, adapters.NativeFollowUp(agentstop.FollowUp), h)),
	}
}

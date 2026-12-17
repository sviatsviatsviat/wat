package portablecopilot

import (
	"github.com/sviatsviatsviat/wat/internal/adapters/common"
	"github.com/sviatsviatsviat/wat/internal/agents/copilot/hooks/agent/agentstop"
	"github.com/sviatsviatsviat/wat/internal/agents/copilot/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/agents/portable/model"
	portablestop "github.com/sviatsviatsviat/wat/internal/agents/portable/stop"
	portablesubagentstop "github.com/sviatsviatsviat/wat/internal/agents/portable/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/core/adapters"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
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

func subagentStop(h hooks.Hook) []hooks.Hook {
	return []hooks.Hook{
		hooks.NewHook(subagentstop.Target(), adapters.Emit(mapSubagentStop, common.NativeFollowUp(subagentstop.FollowUp), h)),
		hooks.NewHook(agentstop.Target(), adapters.Emit(mapAgentStopAsSubagent, common.NativeFollowUp(agentstop.FollowUp), h)),
	}
}

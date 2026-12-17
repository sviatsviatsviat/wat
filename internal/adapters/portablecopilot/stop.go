package portablecopilot

import (
	"github.com/sviatsviatsviat/wat/internal/adapters/common"
	"github.com/sviatsviatsviat/wat/internal/agents/copilot"
	"github.com/sviatsviatsviat/wat/internal/agents/portable/model"
	portablestop "github.com/sviatsviatsviat/wat/internal/agents/portable/stop"
	portablesubagentstop "github.com/sviatsviatsviat/wat/internal/agents/portable/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/core/adapters"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

func mapAgentStop(e copilot.AgentStopEvent) *portablestop.Event {
	// mapAgentStopAsSubagent handles the ones scoped to a subagent.
	if e.IsSubagent() {
		return nil
	}
	return portablestop.FromTurn(envelope(e.Envelope, copilot.AgentStopTarget()), model.TurnEnd{
		Status:         e.Reason(),
		StopHookActive: e.StopHookActive,
	})
}

func mapAgentStopAsSubagent(e copilot.AgentStopEvent) *portablesubagentstop.Event {
	if !e.IsSubagent() {
		return nil
	}
	typ := e.Name()
	if typ == "" {
		typ = e.DisplayName()
	}
	return &portablesubagentstop.Event{Event: portablestop.Event{
		Envelope: envelope(e.Envelope, copilot.AgentStopTarget()),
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

func mapSubagentStop(e copilot.SubagentStopEvent) *portablesubagentstop.Event {
	return &portablesubagentstop.Event{Event: portablestop.Event{
		Envelope: envelope(e.Envelope, copilot.SubagentStopTarget()),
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
		hooks.NewHook(copilot.SubagentStopTarget(), adapters.Emit(mapSubagentStop, common.NativeFollowUp(copilot.SubagentStopFollowUp), h)),
		hooks.NewHook(copilot.AgentStopTarget(), adapters.Emit(mapAgentStopAsSubagent, common.NativeFollowUp(copilot.AgentStopFollowUp), h)),
	}
}

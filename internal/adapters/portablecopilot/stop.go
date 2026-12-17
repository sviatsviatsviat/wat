package portablecopilot

import (
	"github.com/sviatsviatsviat/wat/internal/adapters/common"
	"github.com/sviatsviatsviat/wat/internal/agents/copilot"
	"github.com/sviatsviatsviat/wat/internal/agents/portable"
	"github.com/sviatsviatsviat/wat/internal/core/adapters"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

func mapAgentStop(e copilot.AgentStopEvent) *portable.StopEvent {
	// mapAgentStopAsSubagent handles the ones scoped to a subagent.
	if e.IsSubagent() {
		return nil
	}
	return portable.StopFromTurn(envelope(e.Envelope, copilot.AgentStop.Target()), portable.TurnEnd{
		Status:         e.Reason(),
		StopHookActive: e.StopHookActive,
	})
}

func mapAgentStopAsSubagent(e copilot.AgentStopEvent) *portable.SubagentStopEvent {
	if !e.IsSubagent() {
		return nil
	}
	typ := e.Name()
	if typ == "" {
		typ = e.DisplayName()
	}
	return &portable.SubagentStopEvent{StopEvent: portable.StopEvent{
		Envelope: envelope(e.Envelope, copilot.AgentStop.Target()),
		Subagent: &portable.Subagent{
			Type:   typ,
			Status: e.Reason(),
		},
		Turn: &portable.TurnEnd{
			Status:         e.Reason(),
			StopHookActive: e.StopHookActive,
		},
	}}
}

func mapSubagentStop(e copilot.SubagentStopEvent) *portable.SubagentStopEvent {
	return &portable.SubagentStopEvent{StopEvent: portable.StopEvent{
		Envelope: envelope(e.Envelope, copilot.SubagentStop.Target()),
		Subagent: &portable.Subagent{
			Type:    e.Name(),
			Status:  e.Reason(),
			Summary: e.LastAssistantMessage,
		},
		Turn: &portable.TurnEnd{
			Status:               e.Reason(),
			LastAssistantMessage: e.LastAssistantMessage,
		},
	}}
}

func subagentStop(h hooks.Hook) []hooks.Hook {
	return []hooks.Hook{
		hooks.NewHook(copilot.SubagentStop.Target(), adapters.Emit(mapSubagentStop, common.NativeFollowUp(copilot.SubagentStop.Output), h)),
		hooks.NewHook(copilot.AgentStop.Target(), adapters.Emit(mapAgentStopAsSubagent, common.NativeFollowUp(copilot.AgentStop.Output), h)),
	}
}

package portableclaude

import (
	"github.com/sviatsviatsviat/wat/internal/agents/claude"
	"github.com/sviatsviatsviat/wat/internal/agents/portable"
)

func mapStop(e claude.StopEvent) *portable.StopEvent {
	return portable.StopFromTurn(envelope(e.Envelope, claude.Stop.Target()), portable.TurnEnd{StopHookActive: e.StopHookActive, LastAssistantMessage: e.LastAssistantMessage})
}

func mapSubagentStop(e claude.SubagentStopEvent) *portable.SubagentStopEvent {
	return &portable.SubagentStopEvent{StopEvent: portable.StopEvent{
		Envelope: envelope(e.Envelope, claude.SubagentStop.Target()),
		Subagent: &portable.Subagent{ID: e.AgentID, Type: e.AgentType, Summary: e.LastAssistantMessage},
		Turn:     &portable.TurnEnd{StopHookActive: e.StopHookActive, LastAssistantMessage: e.LastAssistantMessage},
	}}
}

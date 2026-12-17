package portableclaude

import (
	"github.com/sviatsviatsviat/wat/internal/agents/claude"
	"github.com/sviatsviatsviat/wat/internal/agents/portable/model"
	portablestop "github.com/sviatsviatsviat/wat/internal/agents/portable/stop"
	portablesubagentstop "github.com/sviatsviatsviat/wat/internal/agents/portable/subagentstop"
)

func mapStop(e claude.StopEvent) *portablestop.Event {
	return portablestop.FromTurn(envelope(e.Envelope, claude.Stop.Target()), model.TurnEnd{StopHookActive: e.StopHookActive, LastAssistantMessage: e.LastAssistantMessage})
}

func mapSubagentStop(e claude.SubagentStopEvent) *portablesubagentstop.Event {
	return &portablesubagentstop.Event{Event: portablestop.Event{
		Envelope: envelope(e.Envelope, claude.SubagentStop.Target()),
		Subagent: &model.Subagent{ID: e.AgentID, Type: e.AgentType, Summary: e.LastAssistantMessage},
		Turn:     &model.TurnEnd{StopHookActive: e.StopHookActive, LastAssistantMessage: e.LastAssistantMessage},
	}}
}

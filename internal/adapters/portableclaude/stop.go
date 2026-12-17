package portableclaude

import (
	"github.com/sviatsviatsviat/wat/internal/agents/claude/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/agents/claude/hooks/stop/stopevent"
	"github.com/sviatsviatsviat/wat/internal/agents/portable/model"
	portablestop "github.com/sviatsviatsviat/wat/internal/agents/portable/stop"
	portablesubagentstop "github.com/sviatsviatsviat/wat/internal/agents/portable/subagentstop"
)

func mapStop(e stopevent.Event) *portablestop.Event {
	return portablestop.FromTurn(envelope(e.Envelope, stopevent.Target()), model.TurnEnd{StopHookActive: e.StopHookActive, LastAssistantMessage: e.LastAssistantMessage})
}

func mapSubagentStop(e subagentstop.Event) *portablesubagentstop.Event {
	return &portablesubagentstop.Event{Event: portablestop.Event{
		Envelope: envelope(e.Envelope, subagentstop.Target()),
		Subagent: &model.Subagent{ID: e.AgentID, Type: e.AgentType, Summary: e.LastAssistantMessage},
		Turn:     &model.TurnEnd{StopHookActive: e.StopHookActive, LastAssistantMessage: e.LastAssistantMessage},
	}}
}

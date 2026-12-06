package copilot

import (
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/agent/agentstop"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/model"
)

// MapAgentStop returns the portable event for the native AgentStop event e, never nil.
func MapAgentStop(e agentstop.Event) *model.StopEvent {
	return &model.StopEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Turn: &model.TurnEnd{
			Status:         e.Reason(),
			StopHookActive: e.StopHookActive,
		},
	}
}

// MapAgentStopAsSubagent returns the portable event for the native AgentStop event e
// when it is scoped to a subagent (e.IsSubagent), never nil.
func MapAgentStopAsSubagent(e agentstop.Event) *model.StopEvent {
	typ := e.Name()
	if typ == "" {
		typ = e.DisplayName()
	}
	return &model.StopEvent{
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
func MapSubagentStop(e subagentstop.Event) *model.StopEvent {
	return &model.StopEvent{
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

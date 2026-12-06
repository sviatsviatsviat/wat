package claude

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/stop/stopevent"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/model"
)

// MapStop returns the portable event for the native Stop event e, never nil.
func MapStop(e stopevent.Event) *model.StopEvent {
	return &model.StopEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Turn:     &model.TurnEnd{StopHookActive: e.StopHookActive, LastAssistantMessage: e.LastAssistantMessage},
	}
}

// MapSubagentStop returns the portable event for the native SubagentStop event e, never nil.
func MapSubagentStop(e subagentstop.Event) *model.StopEvent {
	return &model.StopEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Subagent: &model.Subagent{ID: e.AgentID, Type: e.AgentType, Summary: e.LastAssistantMessage},
		Turn:     &model.TurnEnd{StopHookActive: e.StopHookActive, LastAssistantMessage: e.LastAssistantMessage},
	}
}

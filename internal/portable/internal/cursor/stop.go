package cursor

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/agent/stopevent"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/model"
)

// MapStop returns the portable event for the native Stop event e, never nil.
func MapStop(e stopevent.Event) *model.StopEvent {
	return &model.StopEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Turn:     &model.TurnEnd{Status: e.Status, LoopCount: e.LoopCount},
	}
}

// MapSubagentStop returns the portable event for the native SubagentStop event e, never nil.
func MapSubagentStop(e subagentstop.Event) *model.StopEvent {
	tp := ""
	if e.AgentTranscriptPath != nil {
		tp = *e.AgentTranscriptPath
	}
	return &model.StopEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Subagent: &model.Subagent{
			ID:             e.SubagentID,
			Type:           e.SubagentType,
			Task:           e.Task,
			Summary:        e.Summary,
			Status:         e.Status,
			TranscriptPath: tp,
			LoopCount:      e.LoopCount,
		},
	}
}

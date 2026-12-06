package portable

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/stopevent"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/subagentstart"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	portablestop "github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	portablesubagentstart "github.com/sviatsviatsviat/wat/internal/hookapis/portable/subagentstart"
)

// MapStop returns the portable event for the native Stop event e, never nil.
func MapStop(e stopevent.Event) *portablestop.Event {
	return &portablestop.Event{
		Envelope: envelope(e.Envelope, e.EventName()),
		Turn:     &model.TurnEnd{Status: e.Status, LoopCount: e.LoopCount},
	}
}

// MapSubagentStop returns the portable event for the native SubagentStop event e, never nil.
func MapSubagentStop(e subagentstop.Event) *portablestop.Event {
	tp := ""
	if e.AgentTranscriptPath != nil {
		tp = *e.AgentTranscriptPath
	}
	return &portablestop.Event{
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

// MapSubagentStart returns the portable event for the native SubagentStart event e, never nil.
func MapSubagentStart(e subagentstart.Event) *portablesubagentstart.Event {
	return portablesubagentstart.FromSubagent(envelope(e.Envelope, e.EventName()), model.Subagent{ID: e.SubagentID, Type: e.SubagentType, Task: e.Task})
}

package portablecursor

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/stopevent"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	portablestop "github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	portablesubagentstop "github.com/sviatsviatsviat/wat/internal/hookapis/portable/subagentstop"
)

func mapStop(e stopevent.Event) *portablestop.Event {
	return portablestop.FromTurn(envelope(e.Envelope, stopevent.Target()), model.TurnEnd{Status: e.Status, LoopCount: e.LoopCount})
}

func mapSubagentStop(e subagentstop.Event) *portablesubagentstop.Event {
	tp := ""
	if e.AgentTranscriptPath != nil {
		tp = *e.AgentTranscriptPath
	}
	return &portablesubagentstop.Event{Event: portablestop.Event{
		Envelope: envelope(e.Envelope, subagentstop.Target()),
		Subagent: &model.Subagent{
			ID:             e.SubagentID,
			Type:           e.SubagentType,
			Task:           e.Task,
			Summary:        e.Summary,
			Status:         e.Status,
			TranscriptPath: tp,
			LoopCount:      e.LoopCount,
		},
	}}
}

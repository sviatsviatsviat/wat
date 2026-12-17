package portablecursor

import (
	"github.com/sviatsviatsviat/wat/internal/agents/cursor"
	"github.com/sviatsviatsviat/wat/internal/agents/portable/model"
	portablestop "github.com/sviatsviatsviat/wat/internal/agents/portable/stop"
	portablesubagentstop "github.com/sviatsviatsviat/wat/internal/agents/portable/subagentstop"
)

func mapStop(e cursor.StopEvent) *portablestop.Event {
	return portablestop.FromTurn(envelope(e.Envelope, cursor.Stop.Target()), model.TurnEnd{Status: e.Status, LoopCount: e.LoopCount})
}

func mapSubagentStop(e cursor.SubagentStopEvent) *portablesubagentstop.Event {
	tp := ""
	if e.AgentTranscriptPath != nil {
		tp = *e.AgentTranscriptPath
	}
	return &portablesubagentstop.Event{Event: portablestop.Event{
		Envelope: envelope(e.Envelope, cursor.SubagentStop.Target()),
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

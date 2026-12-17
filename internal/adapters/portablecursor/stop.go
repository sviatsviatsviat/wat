package portablecursor

import (
	"github.com/sviatsviatsviat/wat/internal/agents/cursor"
	"github.com/sviatsviatsviat/wat/internal/agents/portable"
)

func mapStop(e cursor.StopEvent) *portable.StopEvent {
	return portable.StopFromTurn(envelope(e.Envelope, cursor.Stop.Target()), portable.TurnEnd{Status: e.Status, LoopCount: e.LoopCount})
}

func mapSubagentStop(e cursor.SubagentStopEvent) *portable.SubagentStopEvent {
	tp := ""
	if e.AgentTranscriptPath != nil {
		tp = *e.AgentTranscriptPath
	}
	return &portable.SubagentStopEvent{StopEvent: portable.StopEvent{
		Envelope: envelope(e.Envelope, cursor.SubagentStop.Target()),
		Subagent: &portable.Subagent{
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

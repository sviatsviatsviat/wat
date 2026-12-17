package cursor

import (
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

const subagentStopEventName = "subagentStop"

// SubagentStopEvent is the subagentStop event. Cursor consumes a
// [SubagentStopFollowUp] only when Status is "completed", and caps follow-ups
// with hooks.json loop_limit.
type SubagentStopEvent struct {
	Envelope
	SubagentFields
	// Status is the subagent stop status: "completed", "error", or "aborted".
	Status string `json:"status"`
	// Summary is the output summary from the subagent.
	Summary string `json:"summary"`
	// LoopCount counts, from 0, this subagent's triggered follow-ups, which
	// hooks.json loop_limit caps (default 5).
	LoopCount int `json:"loop_count"`
	// AgentTranscriptPath is the subagent transcript path when present (null on the wire becomes nil).
	AgentTranscriptPath *string `json:"agent_transcript_path"`
}

// SubagentStopTarget is the target of the subagentStop hook event.
func SubagentStopTarget() hooks.Target {
	return hooks.Target{Agent: Dialect, Event: subagentStopEventName}
}

// SubagentStopFollowUp makes Cursor submit text as the next user message, up to
// hooks.json loop_limit, only when the subagent's status is "completed".
func SubagentStopFollowUp(text string) *StopOutput {
	return StopFollowUp(text)
}

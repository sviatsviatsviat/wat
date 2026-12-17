package cursor

import "github.com/sviatsviatsviat/wat/internal/agents/common"

// SubagentStopEvent is the subagentStop event. Cursor consumes a follow-up only
// when Status is "completed", and caps follow-ups with hooks.json loop_limit.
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

// SubagentStop is the subagentStop event, whose hooks make Cursor submit text as
// the next user message, up to hooks.json loop_limit, only when the subagent's
// status is "completed".
var SubagentStop = common.NewReasonEvent[SubagentStopEvent](Dialect, "subagentStop")

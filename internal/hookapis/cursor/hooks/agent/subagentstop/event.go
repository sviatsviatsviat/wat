package subagentstop

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
)

const hookEventName = "subagentStop"

// Event is the subagentStop hook event.
//
// Cursor may send telemetry fields beyond the portable intersection
// (description, duration_ms, message_count, tool_call_count, modified_files).
// Follow-up output is built via [FollowUp]; Cursor only consumes
// followup_message when Status is "completed". Host-side loop caps use the
// hooks.json loop_limit handler option, not an SDK input or output field.
type Event struct {
	common.EventMetadata[cursorSubagentStopEvent] `json:"-"`
	event.Envelope
	event.SubagentFields
	// Status is the subagent stop status: "completed", "error", or "aborted".
	Status string `json:"status"`
	// Summary is the output summary from the subagent.
	Summary string `json:"summary"`
	// LoopCount is how many times a subagentStop follow-up has already triggered
	// for this subagent (starts at 0). Further follow-ups are capped by the
	// hooks.json loop_limit handler option (default 5); that option is install
	// config, not an SDK field.
	LoopCount int `json:"loop_count"`
	// AgentTranscriptPath is the subagent transcript path when present (null on the wire becomes nil).
	AgentTranscriptPath *string `json:"agent_transcript_path"`
}

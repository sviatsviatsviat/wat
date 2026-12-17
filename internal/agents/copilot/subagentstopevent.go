package copilot

import "github.com/sviatsviatsviat/wat/internal/agents/common"

// SubagentStopEvent is the SubagentStop event. VS Code-style Stop payloads with
// agent_name decode as AgentStopEvent instead.
type SubagentStopEvent struct {
	Envelope
	AgentIdentity
	// StopReason is the stop reason (currently always "end_turn" on Copilot).
	StopReason string `json:"stop_reason"`
	// LastAssistantMessage is the full final response, the VS Code name of the
	// camelCase response field. The hook fires before large-response spill
	// handling.
	LastAssistantMessage string `json:"last_assistant_message"`
}

// Reason returns the stop reason.
func (e SubagentStopEvent) Reason() string {
	return e.StopReason
}

// SubagentStop is the SubagentStop event, whose hooks force another subagent
// turn with a reason, by a "block" decision.
var SubagentStop = common.NewReasonEvent[SubagentStopEvent](Dialect, "SubagentStop")

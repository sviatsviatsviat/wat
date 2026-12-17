package copilot

import (
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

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

const subagentStopEventName = "SubagentStop"

// SubagentStopTarget is the target of the SubagentStop hook event.
func SubagentStopTarget() hooks.Target {
	return hooks.Target{Agent: Dialect, Event: subagentStopEventName}
}

// SubagentStopFollowUp forces another subagent turn with reason, by a "block"
// decision.
func SubagentStopFollowUp(reason string) *AgentStopOutput {
	return AgentStopFollowUp(reason)
}

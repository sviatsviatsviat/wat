package copilot

import "github.com/sviatsviatsviat/wat/internal/core/hooks"

// AgentStopEvent is the Stop (agentStop) event, also for subagent stops; check
// IsSubagent. Check StopHookActive before AgentStopFollowUp, to avoid a loop.
type AgentStopEvent struct {
	Envelope
	AgentIdentity
	// StopReason is the stop reason.
	StopReason string `json:"stop_reason"`
	// StopHookActive is true when a prior stop-hook block already forced this
	// turn to continue. Gate AgentStopFollowUp on this flag to avoid runaway
	// loops.
	StopHookActive bool `json:"stop_hook_active"`
}

// IsSubagent reports whether this Stop payload is scoped to a subagent.
func (e AgentStopEvent) IsSubagent() bool {
	return e.AgentName != "" || e.AgentDisplayName != ""
}

// Reason returns the stop reason.
func (e AgentStopEvent) Reason() string {
	return e.StopReason
}

const agentStopEventName = "Stop"

// AgentStopTarget is the target of the Stop hook event.
func AgentStopTarget() hooks.Target {
	return hooks.Target{Agent: Dialect, Event: agentStopEventName}
}

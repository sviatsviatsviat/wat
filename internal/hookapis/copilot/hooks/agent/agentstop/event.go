package agentstop

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
)

const hookEventName = "Stop"

// Event is the Stop (agentStop) event, also for subagent stops; check
// IsSubagent. Check StopHookActive before FollowUp, to avoid a loop.
type Event struct {
	common.EventMetadata[copilotStopEvent] `json:"-"`
	event.Envelope
	event.AgentIdentity
	// StopReason is the stop reason.
	StopReason string `json:"stop_reason"`
	// StopHookActive is true when a prior stop-hook block already forced this
	// turn to continue. Gate FollowUp on this flag to avoid runaway loops.
	StopHookActive bool `json:"stop_hook_active"`
}

// IsSubagent reports whether this Stop payload is scoped to a subagent.
func (e Event) IsSubagent() bool {
	return e.AgentName != "" || e.AgentDisplayName != ""
}

// Reason returns the stop reason.
func (e Event) Reason() string {
	return e.StopReason
}

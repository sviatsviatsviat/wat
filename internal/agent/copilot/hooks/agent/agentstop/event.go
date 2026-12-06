package agentstop

import (
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Event is the Stop (agentStop) hook event.
// When the host scopes the stop to a subagent, AgentName and/or AgentDisplayName
// are set; hook authors should check IsSubagent (or those fields) rather than
// expecting a separate SubagentStop wire name. Explicit SubagentStop wire
// events (including last_assistant_message / modifiedResponse) stay on the
// SubagentStop package.
//
// Check StopHookActive before returning FollowUp: when true, a prior stop hook
// already forced continuation for this turn, and another FollowUp risks a loop.
// Copilot also caps consecutive block decisions; prefer gating on this flag.
type Event struct {
	event.Envelope
	event.AgentIdentity
	// StopReason is the stop reason.
	StopReason string `json:"stop_reason"`
	// StopHookActive is true when a prior stop-hook block already forced this
	// turn to continue. Gate FollowUp on this flag to avoid runaway loops.
	StopHookActive bool `json:"stop_hook_active"`
}

// EventName returns the canonical hook event name.
func (Event) EventName() string { return event.AgentStop }

// IsSubagent reports whether this Stop payload is scoped to a subagent.
func (e Event) IsSubagent() bool {
	return e.AgentName != "" || e.AgentDisplayName != ""
}

// Reason returns the stop reason.
func (e Event) Reason() string {
	return e.StopReason
}

// Target returns the GitHub Copilot Stop hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target {
	return hookkit.Target{Agent: runtime.Dialect, Event: event.AgentStop, Decode: hookkit.EventDecoder[Event](runtime.Codec)}
}

// Target returns the package-level Target, which lets the generic Hook name the
// event it handles.
func (Event) Target() hookkit.Target { return Target() }

// register registers this hook event decoder on c.
func register(c *hookkit.Codec) {
	c.Register(event.AgentStop, Target().Decode)
}

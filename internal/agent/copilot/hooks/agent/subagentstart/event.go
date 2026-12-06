package subagentstart

import (
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Event is the SubagentStart hook event.
type Event struct {
	event.Envelope
	event.AgentIdentity
	// AgentDescription is the agent description.
	AgentDescription string `json:"agent_description"`
}

// EventName returns the canonical hook event name.
func (Event) EventName() string { return event.SubagentStart }

// Target returns the GitHub Copilot SubagentStart hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target {
	return hookkit.Target{Agent: runtime.Dialect, Event: event.SubagentStart, Decode: hookkit.EventDecoder[Event](runtime.Codec)}
}

// Target returns the package-level Target, which lets the generic Hook name the
// event it handles.
func (Event) Target() hookkit.Target { return Target() }

// register registers this hook event decoder on c.
func register(c *hookkit.Codec) {
	c.Register(event.SubagentStart, Target().Decode)
}

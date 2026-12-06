package subagentstart

import (
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "SubagentStart"

// Event is the SubagentStart hook event.
type Event struct {
	hookkit.EventMetadata[copilotSubagentStartEvent] `json:"-"`
	event.Envelope
	event.AgentIdentity
	// AgentDescription is the agent description.
	AgentDescription string `json:"agent_description"`
}

// Target returns the GitHub Copilot SubagentStart hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return copilotSubagentStartEvent{}.Target() }

type copilotSubagentStartEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (copilotSubagentStartEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}

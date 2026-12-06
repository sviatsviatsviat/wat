package subagentstart

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/runtime"
)

const hookEventName = "SubagentStart"

// Event is the SubagentStart hook event.
type Event struct {
	common.EventMetadata[copilotSubagentStartEvent] `json:"-"`
	event.Envelope
	event.AgentIdentity
	// AgentDescription is the agent description.
	AgentDescription string `json:"agent_description"`
}

// Target returns the GitHub Copilot SubagentStart hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return copilotSubagentStartEvent{}.Target() }

type copilotSubagentStartEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (copilotSubagentStartEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}

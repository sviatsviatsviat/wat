package subagentstart

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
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

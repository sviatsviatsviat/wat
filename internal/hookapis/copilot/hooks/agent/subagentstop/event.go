package subagentstop

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
)

const hookEventName = "SubagentStop"

// Event is the SubagentStop event. VS Code-style Stop payloads with agent_name
// decode as AgentStop instead.
type Event struct {
	common.EventMetadata[copilotSubagentStopEvent] `json:"-"`
	event.Envelope
	event.AgentIdentity
	// StopReason is the stop reason (currently always "end_turn" on Copilot).
	StopReason string `json:"stop_reason"`
	// LastAssistantMessage is the full final response, the VS Code name of the
	// camelCase response field. The hook fires before large-response spill
	// handling.
	LastAssistantMessage string `json:"last_assistant_message"`
}

// Reason returns the stop reason.
func (e Event) Reason() string {
	return e.StopReason
}

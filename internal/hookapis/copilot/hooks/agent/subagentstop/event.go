package subagentstop

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/runtime"
)

const hookEventName = "SubagentStop"

// Event is the SubagentStop hook event when the host emits
// hook_event_name "SubagentStop". VS Code-style Stop payloads that include
// agent_name decode as AgentStop instead; use AgentStop.IsSubagent there.
//
// LastAssistantMessage is the full final subagent response text (the VS Code
// compatible name for camelCase input field response). This hook fires before
// large-response spill handling, so the field carries the complete text.
type Event struct {
	common.EventMetadata[copilotSubagentStopEvent] `json:"-"`
	event.Envelope
	event.AgentIdentity
	// StopReason is the stop reason (currently always "end_turn" on Copilot).
	StopReason string `json:"stop_reason"`
	// LastAssistantMessage is the full final subagent response text.
	LastAssistantMessage string `json:"last_assistant_message"`
}

// Reason returns the stop reason.
func (e Event) Reason() string {
	return e.StopReason
}

// Target returns the GitHub Copilot SubagentStop hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return copilotSubagentStopEvent{}.Target() }

type copilotSubagentStopEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (copilotSubagentStopEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}

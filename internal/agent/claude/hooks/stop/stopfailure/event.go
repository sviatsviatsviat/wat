package stopfailure

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "StopFailure"

// Event is the StopFailure hook event.
type Event struct {
	hookkit.EventMetadata[claudeStopFailureEvent] `json:"-"`
	event.Envelope
	// Error is the error category used for matcher filtering (rate_limit, overloaded, …).
	Error string `json:"error"`
	// ErrorDetails holds additional error detail when available.
	ErrorDetails string `json:"error_details"`
	// LastAssistantMessage is the rendered API error text shown in the conversation.
	LastAssistantMessage string `json:"last_assistant_message"`
}

// Target returns the Claude Code StopFailure hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return claudeStopFailureEvent{}.Target() }

type claudeStopFailureEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeStopFailureEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}

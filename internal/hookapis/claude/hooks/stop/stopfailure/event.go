package stopfailure

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const hookEventName = "StopFailure"

// Event is the StopFailure hook event.
type Event struct {
	common.EventMetadata[claudeStopFailureEvent] `json:"-"`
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
func Target() common.Target { return claudeStopFailureEvent{}.Target() }

type claudeStopFailureEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeStopFailureEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}

package erroroccurred

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/runtime"

	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "ErrorOccurred"

// Event is the ErrorOccurred hook event.
type Event struct {
	hookkit.EventMetadata[copilotErrorOccurredEvent] `json:"-"`
	event.Envelope
	// Error is the error payload (string or object).
	Error json.RawMessage `json:"error"`
	// ErrorContext is additional error context.
	ErrorContext string `json:"error_context"`
	// Recoverable is true when the error may be retried.
	Recoverable *bool `json:"recoverable"`
}

// Context returns error context.
func (e Event) Context() string {
	return e.ErrorContext
}

// Detail parses structured error details when present.
func (e Event) Detail() (event.ErrorDetail, bool) {
	if hookkit.NullToNil(e.Error) == nil {
		return event.ErrorDetail{}, false
	}
	var s string
	if json.Unmarshal(e.Error, &s) == nil {
		return event.ErrorDetail{Message: s}, true
	}
	var detail event.ErrorDetail
	if json.Unmarshal(e.Error, &detail) != nil {
		return event.ErrorDetail{}, false
	}
	return detail, true
}

// Target returns the GitHub Copilot ErrorOccurred hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return copilotErrorOccurredEvent{}.Target() }

type copilotErrorOccurredEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (copilotErrorOccurredEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}

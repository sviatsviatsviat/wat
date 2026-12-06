package posttoolusefailure

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/runtime"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
)

const hookEventName = "PostToolUseFailure"

// Event is the PostToolUseFailure hook event.
type Event struct {
	common.EventMetadata[copilotPostToolUseFailureEvent] `json:"-"`
	event.Envelope
	event.ToolFields
	// Error is the failure payload (string or object).
	Error json.RawMessage `json:"error"`
}

// ErrorMessage returns the failure message from the error field.
func (e Event) ErrorMessage() string {
	if len(e.Error) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(e.Error, &s) == nil {
		return s
	}
	var detail event.ErrorDetail
	if json.Unmarshal(e.Error, &detail) == nil {
		return detail.Message
	}
	return string(e.Error)
}

// Target returns the GitHub Copilot PostToolUseFailure hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return copilotPostToolUseFailureEvent{}.Target() }

type copilotPostToolUseFailureEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (copilotPostToolUseFailureEvent) Target() common.Target {
	return common.BoundEventTarget(runtime.Codec, hookEventName, (*Event).BindToolInput)
}

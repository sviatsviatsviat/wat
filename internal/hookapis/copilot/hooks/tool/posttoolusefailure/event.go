package posttoolusefailure

import (
	"encoding/json"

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

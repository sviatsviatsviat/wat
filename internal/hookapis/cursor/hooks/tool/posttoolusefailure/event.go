package posttoolusefailure

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/runtime"
)

const hookEventName = "postToolUseFailure"

// Event is the postToolUseFailure hook event.
//
// Cursor Hooks docs list input fields only (error_message, failure_type,
// duration, is_interrupt); the host does not document consumed stdout JSON for
// this event. Handlers are observe-only.
type Event struct {
	common.EventMetadata[cursorPostToolUseFailureEvent] `json:"-"`
	event.Envelope
	event.TimedToolFields
	// ErrorMessage is the failure message.
	ErrorMessage string `json:"error_message"`
	// FailureType is the failure category.
	FailureType string `json:"failure_type"`
	// IsInterrupt is true when the failure was caused by a user interrupt
	// or cancellation.
	IsInterrupt bool `json:"is_interrupt"`
}

// Target returns the Cursor postToolUseFailure hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return cursorPostToolUseFailureEvent{}.Target() }

type cursorPostToolUseFailureEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorPostToolUseFailureEvent) Target() common.Target {
	return common.BoundEventTarget(runtime.Codec, hookEventName, (*Event).BindTimedTool)
}

package posttoolusefailure

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Event is the postToolUseFailure hook event.
//
// Cursor Hooks docs list input fields only (error_message, failure_type,
// duration, is_interrupt); the host does not document consumed stdout JSON for
// this event. Handlers are observe-only.
type Event struct {
	event.Envelope
	event.ToolFields
	event.DurationFields
	// ErrorMessage is the failure message.
	ErrorMessage string `json:"error_message"`
	// FailureType is the failure category.
	FailureType string `json:"failure_type"`
	// IsInterrupt is true when the failure was caused by a user interrupt
	// or cancellation.
	IsInterrupt bool `json:"is_interrupt"`
}

// EventName returns the canonical hook event name.
func (Event) EventName() string { return event.PostToolUseFailure }

// Target returns the Cursor postToolUseFailure hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target {
	return hookkit.Target{Agent: runtime.Dialect, Event: event.PostToolUseFailure, Decode: decode}
}

// Target returns the package-level Target, which lets the generic Hook name the
// event it handles.
func (Event) Target() hookkit.Target { return Target() }

func decode(raw []byte) (hookkit.Event, error) {
	return hookkit.DecodeEventErr(runtime.Codec, raw, func(e *Event, raw []byte) error {
		if err := e.BindToolInput(raw); err != nil {
			return err
		}
		e.CaptureDurationPresent(raw)
		return nil
	})
}

// register registers this hook event decoder on c.
func register(c *hookkit.Codec) {
	c.Register(event.PostToolUseFailure, decode)
}

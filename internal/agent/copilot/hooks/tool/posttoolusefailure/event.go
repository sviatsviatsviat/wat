package posttoolusefailure

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/runtime"

	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Event is the PostToolUseFailure hook event.
type Event struct {
	event.Envelope
	event.ToolFields
	// Error is the failure payload (string or object).
	Error json.RawMessage `json:"error"`
}

// EventName returns the canonical hook event name.
func (Event) EventName() string { return event.PostToolUseFailure }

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
func Target() hookkit.Target {
	return hookkit.Target{Agent: runtime.Dialect, Event: event.PostToolUseFailure, Decode: decode}
}

// Target returns the package-level Target, which lets the generic Hook name the
// event it handles.
func (Event) Target() hookkit.Target { return Target() }

func decode(raw []byte) (hookkit.Event, error) {
	return hookkit.DecodeEventErr(runtime.Codec, raw, func(e *Event, payload []byte) error {
		return e.BindToolInput(payload)
	})
}

// register registers this hook event decoder on c.
func register(c *hookkit.Codec) {
	c.Register(event.PostToolUseFailure, decode)
}

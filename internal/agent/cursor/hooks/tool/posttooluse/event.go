package posttooluse

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Event is the postToolUse hook event.
type Event struct {
	event.Envelope
	event.ToolFields
	event.DurationFields
	// ToolOutput is the tool output text.
	ToolOutput string `json:"tool_output"`
}

// EventName returns the canonical hook event name.
func (Event) EventName() string { return event.PostToolUse }

// Target returns the Cursor postToolUse hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target {
	return hookkit.Target{Agent: runtime.Dialect, Event: event.PostToolUse, Decode: decode}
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
	c.Register(event.PostToolUse, decode)
}

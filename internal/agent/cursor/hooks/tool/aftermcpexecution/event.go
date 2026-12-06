package aftermcpexecution

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Event is the afterMCPExecution hook event.
//
// Cursor Hooks docs list input fields only (tool_name, tool_input, result_json,
// duration); there are no host-honored output fields. Handlers are observe-only.
// Cloud agents do not load beforeMCPExecution / afterMCPExecution hooks.
type Event struct {
	event.Envelope
	event.ToolFields
	event.DurationFields
	// ResultJSON is the MCP result JSON text.
	ResultJSON string `json:"result_json"`
}

// EventName returns the canonical hook event name.
func (Event) EventName() string { return event.AfterMCPExecution }

// Target returns the Cursor afterMCPExecution hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target {
	return hookkit.Target{Agent: runtime.Dialect, Event: event.AfterMCPExecution, Decode: decode}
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
	c.Register(event.AfterMCPExecution, decode)
}

package posttooluse

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/runtime"

	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Event is the PostToolUse hook event.
type Event struct {
	event.Envelope
	event.ToolFields
	// ToolResult is the tool result.
	ToolResult event.ToolResult `json:"tool_result"`
}

// EventName returns the canonical hook event name.
func (Event) EventName() string { return event.PostToolUse }

// ResultText returns the textual tool result.
func (e Event) ResultText() string {
	return e.ToolResult.Text()
}

// ResultRaw returns the tool result JSON.
func (e Event) ResultRaw() json.RawMessage {
	if e.ToolResult.TextResultForLLM != "" || e.ToolResult.ResultType != "" {
		return event.MarshalToolResult(e.ToolResult)
	}
	return nil
}

// Target returns the GitHub Copilot PostToolUse hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target {
	return hookkit.Target{Agent: runtime.Dialect, Event: event.PostToolUse, Decode: decode}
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
	c.Register(event.PostToolUse, decode)
}

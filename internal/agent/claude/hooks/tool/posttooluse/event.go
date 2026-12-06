package posttooluse

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"

	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Event is the PostToolUse hook event.
type Event struct {
	event.Envelope
	event.ToolFields
	// ToolResponse is the tool response JSON.
	ToolResponse json.RawMessage `json:"tool_response"`
	// DurationMs is the tool execution duration in milliseconds.
	DurationMs int64 `json:"duration_ms"`
}

// EventName returns the hook event name.
func (Event) EventName() string { return event.PostToolUse }

// Target returns the Claude Code PostToolUse hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target {
	return hookkit.Target{Agent: runtime.Dialect, Event: event.PostToolUse, Decode: decode}
}

// Target returns the package-level Target, which lets the generic Hook name the
// event it handles.
func (Event) Target() hookkit.Target { return Target() }

func decode(raw []byte) (hookkit.Event, error) {
	return hookkit.DecodeEventErr(runtime.Codec, raw, func(e *Event, raw []byte) error {
		return e.BindToolInput(raw)
	})
}

// register registers this hook event decoder on c.
func register(c *hookkit.Codec) {
	c.Register(event.PostToolUse, decode)
}

package pretooluse

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Event is the preToolUse hook event.
type Event struct {
	event.Envelope
	event.ToolFields
	// AgentMessage is the pre-call narrative from the agent when present.
	AgentMessage string `json:"agent_message"`
}

// EventName returns the canonical hook event name.
func (Event) EventName() string { return event.PreToolUse }

// ShellCommand extracts the shell command when the tool is Shell.
func (e Event) ShellCommand() string {
	if e.ToolName != "Shell" && e.ToolName != "shell" {
		return ""
	}
	return hookkit.ExtractShellCommand(e.ToolInput.Raw())
}

// Target returns the Cursor preToolUse hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target {
	return hookkit.Target{Agent: runtime.Dialect, Event: event.PreToolUse, Decode: decode}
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
	c.Register(event.PreToolUse, decode)
}

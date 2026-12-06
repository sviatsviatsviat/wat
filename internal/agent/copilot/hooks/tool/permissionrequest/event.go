package permissionrequest

import (
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/tools"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Event is the PermissionRequest hook event.
type Event struct {
	event.Envelope
	event.ToolFields
}

// EventName returns the canonical hook event name.
func (Event) EventName() string { return event.PermissionRequest }

// ShellCommand extracts the shell command when the tool is a shell execution tool.
func (e Event) ShellCommand() string {
	if !tools.IsShellToolName(e.NativeToolName()) {
		return ""
	}
	return hookkit.ExtractShellCommand(e.Input().Raw())
}

// Target returns the GitHub Copilot PermissionRequest hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target {
	return hookkit.Target{Agent: runtime.Dialect, Event: event.PermissionRequest, Decode: decode}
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
	c.Register(event.PermissionRequest, decode)
}

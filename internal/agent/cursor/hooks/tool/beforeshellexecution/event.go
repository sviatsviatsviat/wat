package beforeshellexecution

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Event is the beforeShellExecution hook event.
//
// Permission responses use allow, deny, or ask. Unlike preToolUse (where ask is
// accepted by the schema but not enforced) and subagentStart (where ask is
// treated as deny), Cursor enforces ask on this event and escalates to the user.
// Deny writes agent_message by default and exits with PermissionDenyExit (2);
// chain WithUserMessage for a client-facing message. Prefer Deny when blocking
// without prompting, and Ask when the host should request approval.
type Event struct {
	event.Envelope
	// Command is the shell command about to run.
	Command string `json:"command"`
	// Sandbox reports whether the command runs in a sandbox.
	Sandbox bool `json:"sandbox"`
}

// EventName returns the canonical hook event name.
func (Event) EventName() string { return event.BeforeShellExecution }

// Target returns the Cursor beforeShellExecution hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target {
	return hookkit.Target{Agent: runtime.Dialect, Event: event.BeforeShellExecution, Decode: hookkit.EventDecoder[Event](runtime.Codec)}
}

// Target returns the package-level Target, which lets the generic Hook name the
// event it handles.
func (Event) Target() hookkit.Target { return Target() }

// register registers this hook event decoder on c.
func register(c *hookkit.Codec) {
	c.Register(event.BeforeShellExecution, Target().Decode)
}

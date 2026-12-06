package beforeshellexecution

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/runtime"
)

const hookEventName = "beforeShellExecution"

// Event is the beforeShellExecution hook event.
//
// Permission responses use allow, deny, or ask. Unlike preToolUse (where ask is
// accepted by the schema but not enforced) and subagentStart (where ask is
// treated as deny), Cursor enforces ask on this event and escalates to the user.
// Deny writes agent_message by default and exits with PermissionDenyExit (2);
// chain WithUserMessage for a client-facing message. Prefer Deny when blocking
// without prompting, and Ask when the host should request approval.
type Event struct {
	common.EventMetadata[cursorBeforeShellExecutionEvent] `json:"-"`
	event.Envelope
	// Command is the shell command about to run.
	Command string `json:"command"`
	// Sandbox reports whether the command runs in a sandbox.
	Sandbox bool `json:"sandbox"`
}

// Target returns the Cursor beforeShellExecution hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return cursorBeforeShellExecutionEvent{}.Target() }

type cursorBeforeShellExecutionEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorBeforeShellExecutionEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}

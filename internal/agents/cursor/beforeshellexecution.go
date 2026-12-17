package cursor

import (
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

const beforeShellExecutionEventName = "beforeShellExecution"

// BeforeShellExecutionEvent is the beforeShellExecution hook event.
//
// Unlike on preToolUse, where ask is accepted by the schema but not enforced,
// Cursor enforces ask on this event and escalates to the user.
type BeforeShellExecutionEvent struct {
	Envelope
	// Command is the shell command about to run.
	Command string `json:"command"`
}

// BeforeShellExecutionTarget is the target of the beforeShellExecution hook event.
func BeforeShellExecutionTarget() hooks.Target {
	return hooks.Target{Agent: Dialect, Event: beforeShellExecutionEventName}
}

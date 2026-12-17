package cursor

import (
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

const beforeMCPExecutionEventName = "beforeMCPExecution"

// BeforeMCPExecutionEvent is the beforeMCPExecution event, with url (remote) or command (stdio).
// Cursor fails open without failClosed: true; cloud agents lack this event.
type BeforeMCPExecutionEvent struct {
	Envelope
	ToolFields
}

// BeforeMCPExecutionTarget is the target of the beforeMCPExecution event.
func BeforeMCPExecutionTarget() hooks.Target {
	return hooks.Target{Agent: Dialect, Event: beforeMCPExecutionEventName}
}

package beforeshellexecution

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
)

const hookEventName = "beforeShellExecution"

// Event is the beforeShellExecution hook event.
//
// Permission responses use allow, deny, or ask. Unlike preToolUse (where ask is
// accepted by the schema but not enforced) and subagentStart (where ask is
// treated as deny), Cursor enforces ask on this event and escalates to the user.
// Deny writes agent_message and exits with PermissionDenyExit (2).
type Event struct {
	common.EventMetadata[cursorBeforeShellExecutionEvent] `json:"-"`
	event.Envelope
	// Command is the shell command about to run.
	Command string `json:"command"`
}

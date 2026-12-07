package beforeshellexecution

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
)

const hookEventName = "beforeShellExecution"

// Event is the beforeShellExecution hook event.
//
// Unlike on preToolUse, where ask is accepted by the schema but not enforced,
// Cursor enforces ask on this event and escalates to the user.
type Event struct {
	common.EventMetadata[cursorBeforeShellExecutionEvent] `json:"-"`
	event.Envelope
	// Command is the shell command about to run.
	Command string `json:"command"`
}

package beforemcpexecution

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
)

const hookEventName = "beforeMCPExecution"

// Event is the beforeMCPExecution event, with url (remote) or command (stdio).
// Cursor fails open without failClosed: true; cloud agents lack this event.
type Event struct {
	common.EventMetadata[cursorBeforeMCPExecutionEvent] `json:"-"`
	event.Envelope
	event.ToolFields
}

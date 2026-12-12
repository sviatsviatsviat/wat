package beforemcpexecution

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
)

const hookEventName = "beforeMCPExecution"

// Event is the beforeMCPExecution hook event, which Cursor calls before an MCP
// tool runs. The payload has tool_name, tool_input and url (remote server) or
// command (stdio).
//
// Cursor fails open by default; a security-critical gate needs failClosed:
// true on the hooks.json handler. Cloud agents do not have this event.
type Event struct {
	common.EventMetadata[cursorBeforeMCPExecutionEvent] `json:"-"`
	event.Envelope
	event.ToolFields
}

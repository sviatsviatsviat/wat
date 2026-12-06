package beforemcpexecution

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/runtime"
)

const hookEventName = "beforeMCPExecution"

// Event is the beforeMCPExecution hook event. Cursor calls it before an MCP
// tool runs so authors can allow, deny, or ask. The wire payload includes
// tool_name and tool_input plus either url (remote MCP server) or command
// (stdio MCP server).
//
// Cursor's default hook failure policy is fail-open. For security-critical
// MCP gates, set failClosed: true on the hooks.json handler so crash, timeout,
// or invalid JSON blocks the tool instead of allowing it. This event is
// deferred / not available for cloud agents per Cursor Hooks docs.
type Event struct {
	common.EventMetadata[cursorBeforeMCPExecutionEvent] `json:"-"`
	event.Envelope
	event.ToolFields
	// URL is the remote MCP server URL when present on the wire.
	URL string `json:"url"`
	// Command is the stdio MCP server command when present on the wire.
	Command string `json:"command"`
}

// Target returns the Cursor beforeMCPExecution hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return cursorBeforeMCPExecutionEvent{}.Target() }

type cursorBeforeMCPExecutionEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorBeforeMCPExecutionEvent) Target() common.Target {
	return common.BoundEventTarget(runtime.Codec, hookEventName, (*Event).BindToolInput)
}

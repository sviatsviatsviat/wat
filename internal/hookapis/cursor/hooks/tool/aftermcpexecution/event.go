package aftermcpexecution

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/runtime"
)

const hookEventName = "afterMCPExecution"

// Event is the afterMCPExecution hook event.
//
// Cursor Hooks docs list input fields only (tool_name, tool_input, result_json,
// duration); there are no host-honored output fields. Handlers are observe-only.
// Cloud agents do not load beforeMCPExecution / afterMCPExecution hooks.
type Event struct {
	common.EventMetadata[cursorAfterMCPExecutionEvent] `json:"-"`
	event.Envelope
	event.TimedToolFields
	// ResultJSON is the MCP result JSON text.
	ResultJSON string `json:"result_json"`
}

// Target returns the Cursor afterMCPExecution hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return cursorAfterMCPExecutionEvent{}.Target() }

type cursorAfterMCPExecutionEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorAfterMCPExecutionEvent) Target() common.Target {
	return common.BoundEventTarget(runtime.Codec, hookEventName, (*Event).BindTimedTool)
}

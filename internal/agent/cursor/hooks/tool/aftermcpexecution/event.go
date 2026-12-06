package aftermcpexecution

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "afterMCPExecution"

// Event is the afterMCPExecution hook event.
//
// Cursor Hooks docs list input fields only (tool_name, tool_input, result_json,
// duration); there are no host-honored output fields. Handlers are observe-only.
// Cloud agents do not load beforeMCPExecution / afterMCPExecution hooks.
type Event struct {
	hookkit.EventMetadata[cursorAfterMCPExecutionEvent] `json:"-"`
	event.Envelope
	event.TimedToolFields
	// ResultJSON is the MCP result JSON text.
	ResultJSON string `json:"result_json"`
}

// Target returns the Cursor afterMCPExecution hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return cursorAfterMCPExecutionEvent{}.Target() }

type cursorAfterMCPExecutionEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorAfterMCPExecutionEvent) Target() hookkit.Target {
	return hookkit.BoundEventTarget(runtime.Codec, hookEventName, (*Event).BindTimedTool)
}

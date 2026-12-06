package aftershellexecution

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "afterShellExecution"

// Event is the afterShellExecution hook event.
//
// Cursor Hooks docs list input fields only (command, output, duration, sandbox);
// the host does not document consumed stdout JSON for this event. Handlers are
// observe-only.
type Event struct {
	hookkit.EventMetadata[cursorAfterShellExecutionEvent] `json:"-"`
	event.Envelope
	event.DurationFields
	// Command is the shell command that ran.
	Command string `json:"command"`
	// Output is the terminal output.
	Output string `json:"output"`
	// Sandbox reports whether the command ran in a sandboxed environment.
	Sandbox bool `json:"sandbox"`
}

// Target returns the Cursor afterShellExecution hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return cursorAfterShellExecutionEvent{}.Target() }

type cursorAfterShellExecutionEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorAfterShellExecutionEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, decode)
}

func decode(raw []byte) (hookkit.Event, error) {
	return hookkit.DecodeEvent(runtime.Codec, raw, func(e *Event, raw []byte) {
		e.CaptureDurationPresent(raw)
	})
}

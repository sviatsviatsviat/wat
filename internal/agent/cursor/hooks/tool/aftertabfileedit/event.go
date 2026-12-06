package aftertabfileedit

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "afterTabFileEdit"

// Event is the afterTabFileEdit hook event.
type Event struct {
	hookkit.EventMetadata[cursorAfterTabFileEditEvent] `json:"-"`
	event.Envelope
	// FilePath is the edited file path.
	FilePath string `json:"file_path"`
	// Edits are the applied Tab edits, including range and line context.
	Edits []event.TabEdit `json:"edits"`
}

// Target returns the Cursor afterTabFileEdit hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return cursorAfterTabFileEditEvent{}.Target() }

type cursorAfterTabFileEditEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorAfterTabFileEditEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}

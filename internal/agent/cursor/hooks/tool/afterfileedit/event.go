package afterfileedit

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "afterFileEdit"

// Event is the afterFileEdit hook event.
//
// Cursor documents no output fields for this event; handlers observe the edit
// and rely on side effects (for example formatting the file on disk).
type Event struct {
	hookkit.EventMetadata[cursorAfterFileEditEvent] `json:"-"`
	event.Envelope
	// FilePath is the edited file path.
	FilePath string `json:"file_path"`
	// Edits are the applied edits.
	Edits []event.Edit `json:"edits"`
}

// Target returns the Cursor afterFileEdit hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return cursorAfterFileEditEvent{}.Target() }

type cursorAfterFileEditEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorAfterFileEditEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}

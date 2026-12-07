package afterfileedit

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
)

const hookEventName = "afterFileEdit"

// Event is the afterFileEdit hook event.
//
// Cursor documents no output fields for this event; handlers observe the edit
// and rely on side effects (for example formatting the file on disk).
type Event struct {
	common.EventMetadata[cursorAfterFileEditEvent] `json:"-"`
	event.Envelope
	// FilePath is the edited file path.
	FilePath string `json:"file_path"`
	// Edits are the applied edits.
	Edits []event.Edit `json:"edits"`
}

// Target returns the Cursor afterFileEdit hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return cursorAfterFileEditEvent{}.Target() }

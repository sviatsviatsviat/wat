package aftertabfileedit

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
)

const hookEventName = "afterTabFileEdit"

// Event is the afterTabFileEdit hook event.
type Event struct {
	common.EventMetadata[cursorAfterTabFileEditEvent] `json:"-"`
	event.Envelope
	// FilePath is the edited file path.
	FilePath string `json:"file_path"`
	// Edits are the applied Tab edits, including range and line context.
	Edits []event.TabEdit `json:"edits"`
}

// Target returns the Cursor afterTabFileEdit hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return cursorAfterTabFileEditEvent{}.Target() }

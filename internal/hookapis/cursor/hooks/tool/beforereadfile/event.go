package beforereadfile

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
)

const hookEventName = "beforeReadFile"

// Event is the beforeReadFile hook event.
type Event struct {
	common.EventMetadata[cursorBeforeReadFileEvent] `json:"-"`
	event.Envelope
}

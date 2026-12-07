package precompact

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
)

const hookEventName = "preCompact"

// Event is the preCompact hook event.
// Cursor documents this as observational: handlers cannot block or modify
// compaction (the user_message it accepts is not sent by wat).
type Event struct {
	common.EventMetadata[cursorPreCompactEvent] `json:"-"`
	event.Envelope
	// Trigger is the compaction trigger ("auto" or "manual").
	Trigger string `json:"trigger"`
}

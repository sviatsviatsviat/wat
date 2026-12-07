package sessionstart

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
)

const hookEventName = "sessionStart"

// Event is the sessionStart hook event.
//
// Cursor runs sessionStart as fire-and-forget: the agent loop does not wait
// for or enforce a blocking response. The wire schema also accepts continue
// and user_message output fields, but current callers do not enforce them;
// session creation proceeds even when continue is false. wat sends only
// additional_context, via [Output].
//
// sessionStart is not available for Cursor cloud agents.
type Event struct {
	common.EventMetadata[cursorSessionStartEvent] `json:"-"`
	event.Envelope
	// IsBackgroundAgent reports whether this is a background agent session.
	IsBackgroundAgent bool `json:"is_background_agent"`
}

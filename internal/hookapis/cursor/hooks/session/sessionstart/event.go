package sessionstart

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/runtime"
)

const hookEventName = "sessionStart"

// Event is the sessionStart hook event.
//
// Cursor runs sessionStart as fire-and-forget: the agent loop does not wait
// for or enforce a blocking response. The wire schema also accepts continue
// and user_message output fields, but current callers do not enforce them;
// session creation proceeds even when continue is false. Prefer env and
// additional_context via [Output].
//
// sessionStart is not available for Cursor cloud agents.
type Event struct {
	common.EventMetadata[cursorSessionStartEvent] `json:"-"`
	event.Envelope
	// IsBackgroundAgent reports whether this is a background agent session.
	IsBackgroundAgent bool `json:"is_background_agent"`
	// ComposerMode is the composer mode when present on the wire
	// ("agent", "ask", or "edit").
	ComposerMode string `json:"composer_mode"`
}

// Target returns the Cursor sessionStart hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return cursorSessionStartEvent{}.Target() }

type cursorSessionStartEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorSessionStartEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}

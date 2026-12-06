package sessionstart

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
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
	event.Envelope
	// IsBackgroundAgent reports whether this is a background agent session.
	IsBackgroundAgent bool `json:"is_background_agent"`
	// ComposerMode is the composer mode when present on the wire
	// ("agent", "ask", or "edit").
	ComposerMode string `json:"composer_mode"`
}

// EventName returns the canonical hook event name.
func (Event) EventName() string { return hookEventName }

// Target returns the Cursor sessionStart hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target {
	return hookkit.Target{Agent: runtime.Dialect, Event: hookEventName, Decode: hookkit.EventDecoder[Event](runtime.Codec)}
}

// Target returns the package-level Target, which lets the generic Hook name the
// event it handles.
func (Event) Target() hookkit.Target { return Target() }

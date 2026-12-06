package sessionend

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "sessionEnd"

// Event is the sessionEnd hook event.
//
// sessionEnd is fire-and-forget: handlers observe only and the host ignores
// any response body. Cursor documents this hook for IDE composer sessions; it
// is not available for cloud agents.
type Event struct {
	hookkit.EventMetadata[cursorSessionEndEvent] `json:"-"`
	event.Envelope
	// Reason is how the session ended (for example completed, aborted, error,
	// window_close, or user_close).
	Reason string `json:"reason"`
	// DurationMs is the total session duration in milliseconds when present.
	DurationMs int64 `json:"duration_ms"`
	// IsBackgroundAgent reports whether this was a background agent session.
	IsBackgroundAgent bool `json:"is_background_agent"`
	// FinalStatus is the final status of the session when present.
	FinalStatus string `json:"final_status"`
	// ErrorMessage is the error details when Reason is "error" (optional).
	ErrorMessage string `json:"error_message"`
}

// Target returns the Cursor sessionEnd hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return cursorSessionEndEvent{}.Target() }

type cursorSessionEndEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorSessionEndEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}

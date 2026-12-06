package sessionend

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const hookEventName = "SessionEnd"

// Event is the SessionEnd hook event.
type Event struct {
	common.EventMetadata[claudeSessionEndEvent] `json:"-"`
	event.Envelope
	// Reason is the session end reason.
	Reason string `json:"reason"`
}

// Target returns the Claude Code SessionEnd hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return claudeSessionEndEvent{}.Target() }

type claudeSessionEndEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeSessionEndEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}

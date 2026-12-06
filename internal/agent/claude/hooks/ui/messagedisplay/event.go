package messagedisplay

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "MessageDisplay"

// Event is the MessageDisplay hook event.
type Event struct {
	hookkit.EventMetadata[claudeMessageDisplayEvent] `json:"-"`
	event.Envelope
	// TurnID is the turn identifier.
	TurnID string `json:"turn_id"`
	// MessageID is the message identifier.
	MessageID string `json:"message_id"`
	// Index is the message index in the turn.
	Index int `json:"index"`
	// Final is true when this is the final delta.
	Final bool `json:"final"`
	// Delta is the streamed message delta.
	Delta string `json:"delta"`
}

// Target returns the Claude Code MessageDisplay hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return claudeMessageDisplayEvent{}.Target() }

type claudeMessageDisplayEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeMessageDisplayEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}

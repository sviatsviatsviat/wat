package stopevent

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "Stop"

// Event is the Stop hook event.
type Event struct {
	hookkit.EventMetadata[claudeStopEvent] `json:"-"`
	event.Envelope
	event.StopActiveFields
}

// Target returns the Claude Code Stop hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return claudeStopEvent{}.Target() }

type claudeStopEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeStopEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}

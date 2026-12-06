package subagentstart

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "SubagentStart"

// Event is the SubagentStart hook event.
type Event struct {
	hookkit.EventMetadata[claudeSubagentStartEvent] `json:"-"`
	event.Envelope
}

// Target returns the Claude Code SubagentStart hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return claudeSubagentStartEvent{}.Target() }

type claudeSubagentStartEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeSubagentStartEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}

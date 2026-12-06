package precompact

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "PreCompact"

// Event is the PreCompact hook event.
type Event struct {
	hookkit.EventMetadata[claudePreCompactEvent] `json:"-"`
	event.Envelope
	// Trigger is the compaction trigger (manual, auto).
	Trigger string `json:"trigger"`
	// CustomInstructions are user-provided compaction instructions.
	CustomInstructions string `json:"custom_instructions"`
}

// Target returns the Claude Code PreCompact hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return claudePreCompactEvent{}.Target() }

type claudePreCompactEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudePreCompactEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}

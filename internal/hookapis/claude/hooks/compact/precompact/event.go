package precompact

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const hookEventName = "PreCompact"

// Event is the PreCompact hook event.
type Event struct {
	common.EventMetadata[claudePreCompactEvent] `json:"-"`
	event.Envelope
	// Trigger is the compaction trigger (manual, auto).
	Trigger string `json:"trigger"`
	// CustomInstructions are user-provided compaction instructions.
	CustomInstructions string `json:"custom_instructions"`
}

// Target returns the Claude Code PreCompact hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return claudePreCompactEvent{}.Target() }

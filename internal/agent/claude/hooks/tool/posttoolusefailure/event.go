package posttoolusefailure

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "PostToolUseFailure"

// Event is the PostToolUseFailure hook event.
type Event struct {
	hookkit.EventMetadata[claudePostToolUseFailureEvent] `json:"-"`
	event.Envelope
	event.ToolFields
	// Error is the failure message.
	Error string `json:"error"`
	// IsInterrupt is true when the failure was caused by an interrupt.
	IsInterrupt bool `json:"is_interrupt"`
	// DurationMs is the tool execution duration in milliseconds.
	DurationMs int64 `json:"duration_ms"`
}

// Target returns the Claude Code PostToolUseFailure hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return claudePostToolUseFailureEvent{}.Target() }

type claudePostToolUseFailureEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudePostToolUseFailureEvent) Target() hookkit.Target {
	return hookkit.BoundEventTarget(runtime.Codec, hookEventName, (*Event).BindToolInput)
}

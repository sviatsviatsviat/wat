package posttoolusefailure

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const hookEventName = "PostToolUseFailure"

// Event is the PostToolUseFailure hook event.
type Event struct {
	common.EventMetadata[claudePostToolUseFailureEvent] `json:"-"`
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
func Target() common.Target { return claudePostToolUseFailureEvent{}.Target() }

type claudePostToolUseFailureEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudePostToolUseFailureEvent) Target() common.Target {
	return common.BoundEventTarget(runtime.Codec, hookEventName, (*Event).BindToolInput)
}

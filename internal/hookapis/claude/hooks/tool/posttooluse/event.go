package posttooluse

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const hookEventName = "PostToolUse"

const postToolUseFailureName = "PostToolUseFailure"

// Event is the PostToolUse hook event.
type Event struct {
	common.EventMetadata[claudePostToolUseEvent] `json:"-"`
	event.Envelope
	event.ToolFields
	// ToolResponse is the tool response JSON.
	ToolResponse json.RawMessage `json:"tool_response"`
	// DurationMs is the tool execution duration in milliseconds.
	DurationMs int64 `json:"duration_ms"`
}

// Target returns the Claude Code PostToolUse hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return claudePostToolUseEvent{}.Target() }

type claudePostToolUseEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudePostToolUseEvent) Target() common.Target {
	return common.BoundEventTarget(runtime.Codec, hookEventName, (*Event).BindToolInput)
}

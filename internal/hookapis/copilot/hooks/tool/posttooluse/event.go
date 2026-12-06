package posttooluse

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/runtime"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
)

const hookEventName = "PostToolUse"

// Event is the PostToolUse hook event.
type Event struct {
	common.EventMetadata[copilotPostToolUseEvent] `json:"-"`
	event.Envelope
	event.ToolFields
	// ToolResult is the tool result.
	ToolResult event.ToolResult `json:"tool_result"`
}

// ResultText returns the textual tool result.
func (e Event) ResultText() string {
	return e.ToolResult.Text()
}

// ResultRaw returns the tool result JSON.
func (e Event) ResultRaw() json.RawMessage {
	if e.ToolResult.TextResultForLLM != "" || e.ToolResult.ResultType != "" {
		return event.MarshalToolResult(e.ToolResult)
	}
	return nil
}

// Target returns the GitHub Copilot PostToolUse hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return copilotPostToolUseEvent{}.Target() }

type copilotPostToolUseEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (copilotPostToolUseEvent) Target() common.Target {
	return common.BoundEventTarget(runtime.Codec, hookEventName, (*Event).BindToolInput)
}

package posttooluse

import (
	"encoding/json"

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
}

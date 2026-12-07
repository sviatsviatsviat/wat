package posttooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
)

const hookEventName = "postToolUse"

// Event is the postToolUse hook event.
type Event struct {
	common.EventMetadata[cursorPostToolUseEvent] `json:"-"`
	event.Envelope
	event.TimedToolFields
	// ToolOutput is the tool output text.
	ToolOutput string `json:"tool_output"`
}

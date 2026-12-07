package pretooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const hookEventName = "PreToolUse"

// Event is the PreToolUse hook event.
type Event struct {
	common.EventMetadata[claudePreToolUseEvent] `json:"-"`
	event.Envelope
	event.ToolFields
}

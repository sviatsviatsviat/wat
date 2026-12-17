package pretooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/event"
)

const hookEventName = "PreToolUse"

// Event is the PreToolUse hook event.
type Event struct {
	event.Envelope
	event.ToolFields
}

package pretooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/event"
)

const hookEventName = "PreToolUse"

// Event is the PreToolUse hook event.
type Event struct {
	event.ToolInvocation
}

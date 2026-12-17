package pretooluse

import (
	"github.com/sviatsviatsviat/wat/internal/agents/copilot/event"
)

const hookEventName = "PreToolUse"

// Event is the PreToolUse hook event.
type Event struct {
	event.ToolInvocation
}

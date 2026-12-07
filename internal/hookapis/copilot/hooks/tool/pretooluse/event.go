package pretooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
)

const hookEventName = "PreToolUse"

// Event is the PreToolUse hook event.
type Event struct {
	common.EventMetadata[copilotPreToolUseEvent] `json:"-"`
	event.ToolInvocation
}

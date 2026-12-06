package pretooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/runtime"
)

const hookEventName = "PreToolUse"

// Event is the PreToolUse hook event.
type Event struct {
	common.EventMetadata[copilotPreToolUseEvent] `json:"-"`
	event.ToolInvocation
}

// Target returns the GitHub Copilot PreToolUse hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return copilotPreToolUseEvent{}.Target() }

type copilotPreToolUseEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (copilotPreToolUseEvent) Target() common.Target {
	return common.BoundEventTarget(runtime.Codec, hookEventName, (*Event).BindToolInput)
}

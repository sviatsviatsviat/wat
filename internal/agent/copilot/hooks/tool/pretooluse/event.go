package pretooluse

import (
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "PreToolUse"

// Event is the PreToolUse hook event.
type Event struct {
	hookkit.EventMetadata[copilotPreToolUseEvent] `json:"-"`
	event.ToolInvocation
}

// Target returns the GitHub Copilot PreToolUse hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return copilotPreToolUseEvent{}.Target() }

type copilotPreToolUseEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (copilotPreToolUseEvent) Target() hookkit.Target {
	return hookkit.BoundEventTarget(runtime.Codec, hookEventName, (*Event).BindToolInput)
}

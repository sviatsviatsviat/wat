package permissionrequest

import (
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "PermissionRequest"

// Event is the PermissionRequest hook event.
type Event struct {
	hookkit.EventMetadata[copilotPermissionRequestEvent] `json:"-"`
	event.ToolInvocation
}

// Target returns the GitHub Copilot PermissionRequest hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return copilotPermissionRequestEvent{}.Target() }

type copilotPermissionRequestEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (copilotPermissionRequestEvent) Target() hookkit.Target {
	return hookkit.BoundEventTarget(runtime.Codec, hookEventName, (*Event).BindToolInput)
}

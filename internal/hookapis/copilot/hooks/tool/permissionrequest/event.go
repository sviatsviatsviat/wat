package permissionrequest

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/runtime"
)

const hookEventName = "PermissionRequest"

// Event is the PermissionRequest hook event.
type Event struct {
	common.EventMetadata[copilotPermissionRequestEvent] `json:"-"`
	event.ToolInvocation
}

// Target returns the GitHub Copilot PermissionRequest hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return copilotPermissionRequestEvent{}.Target() }

type copilotPermissionRequestEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (copilotPermissionRequestEvent) Target() common.Target {
	return common.BoundEventTarget(runtime.Codec, hookEventName, (*Event).BindToolInput)
}

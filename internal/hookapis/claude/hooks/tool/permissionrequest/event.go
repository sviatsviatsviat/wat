package permissionrequest

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const hookEventName = "PermissionRequest"

// Event is the PermissionRequest hook event.
type Event struct {
	common.EventMetadata[claudePermissionRequestEvent] `json:"-"`
	event.Envelope
	event.ToolFields
	// PermissionSuggestions are optional "always allow" options from the
	// permission dialog. Echo one or more as updatedPermissions on allow to
	// apply them without prompting the user.
	PermissionSuggestions []event.PermissionUpdate `json:"permission_suggestions,omitempty"`
}

// Target returns the Claude Code PermissionRequest hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return claudePermissionRequestEvent{}.Target() }

type claudePermissionRequestEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudePermissionRequestEvent) Target() common.Target {
	return common.BoundEventTarget(runtime.Codec, hookEventName, (*Event).BindToolInput)
}

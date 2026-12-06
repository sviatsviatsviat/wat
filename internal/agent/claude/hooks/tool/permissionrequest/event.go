package permissionrequest

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "PermissionRequest"

// Event is the PermissionRequest hook event.
type Event struct {
	hookkit.EventMetadata[claudePermissionRequestEvent] `json:"-"`
	event.Envelope
	event.ToolFields
	// PermissionSuggestions are optional "always allow" options from the
	// permission dialog. Echo one or more as updatedPermissions on allow to
	// apply them without prompting the user.
	PermissionSuggestions []event.PermissionUpdate `json:"permission_suggestions,omitempty"`
}

// Target returns the Claude Code PermissionRequest hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return claudePermissionRequestEvent{}.Target() }

type claudePermissionRequestEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudePermissionRequestEvent) Target() hookkit.Target {
	return hookkit.BoundEventTarget(runtime.Codec, hookEventName, (*Event).BindToolInput)
}

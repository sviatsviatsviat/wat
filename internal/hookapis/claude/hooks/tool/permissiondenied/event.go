package permissiondenied

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const hookEventName = "PermissionDenied"

// Event is the PermissionDenied hook event.
type Event struct {
	common.EventMetadata[claudePermissionDeniedEvent] `json:"-"`
	event.Envelope
	event.ToolFields
	// Reason is the classifier denial reason.
	Reason string `json:"reason"`
}

// Target returns the Claude Code PermissionDenied hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return claudePermissionDeniedEvent{}.Target() }

type claudePermissionDeniedEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudePermissionDeniedEvent) Target() common.Target {
	return common.BoundEventTarget(runtime.Codec, hookEventName, (*Event).BindToolInput)
}

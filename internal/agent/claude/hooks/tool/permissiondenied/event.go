package permissiondenied

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "PermissionDenied"

// Event is the PermissionDenied hook event.
type Event struct {
	hookkit.EventMetadata[claudePermissionDeniedEvent] `json:"-"`
	event.Envelope
	event.ToolFields
	// Reason is the classifier denial reason.
	Reason string `json:"reason"`
}

// Target returns the Claude Code PermissionDenied hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return claudePermissionDeniedEvent{}.Target() }

type claudePermissionDeniedEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudePermissionDeniedEvent) Target() hookkit.Target {
	return hookkit.BoundEventTarget(runtime.Codec, hookEventName, (*Event).BindToolInput)
}

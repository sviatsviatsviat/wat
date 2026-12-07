package permissiondenied

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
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

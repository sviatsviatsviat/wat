package notification

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const hookEventName = "Notification"

// Event is the Notification hook event.
type Event struct {
	common.EventMetadata[claudeNotificationEvent] `json:"-"`
	event.Envelope
	// Message is the notification message.
	Message string `json:"message"`
	// NotificationType is the notification category.
	NotificationType string `json:"notification_type"`
}

// Target returns the Claude Code Notification hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return claudeNotificationEvent{}.Target() }

type claudeNotificationEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeNotificationEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}

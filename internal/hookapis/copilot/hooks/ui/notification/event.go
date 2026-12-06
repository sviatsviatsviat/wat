package notification

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/runtime"
)

const hookEventName = "Notification"

// Event is the notification hook event.
type Event struct {
	common.EventMetadata[copilotNotificationEvent] `json:"-"`
	event.Envelope
	// Message is the notification message.
	Message string `json:"message"`
	// Title is the notification title.
	Title string `json:"title"`
	// NotificationType is the notification category (VS Code).
	NotificationType string `json:"notification_type"`
}

// Target returns the GitHub Copilot Notification hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return copilotNotificationEvent{}.Target() }

type copilotNotificationEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (copilotNotificationEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}

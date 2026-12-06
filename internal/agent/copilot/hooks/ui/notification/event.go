package notification

import (
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "Notification"

// Event is the notification hook event.
type Event struct {
	hookkit.EventMetadata[copilotNotificationEvent] `json:"-"`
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
func Target() hookkit.Target { return copilotNotificationEvent{}.Target() }

type copilotNotificationEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (copilotNotificationEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}

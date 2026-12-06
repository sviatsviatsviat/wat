package notification

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "Notification"

// Event is the Notification hook event.
type Event struct {
	hookkit.EventMetadata[claudeNotificationEvent] `json:"-"`
	event.Envelope
	// Message is the notification message.
	Message string `json:"message"`
	// NotificationType is the notification category.
	NotificationType string `json:"notification_type"`
}

// Target returns the Claude Code Notification hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return claudeNotificationEvent{}.Target() }

type claudeNotificationEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeNotificationEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}

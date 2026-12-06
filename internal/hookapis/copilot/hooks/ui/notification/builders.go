package notification

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
)

// Context returns a context-injection-only Notification result.
func Context(text string) Output {
	return event.ContextResult(text)
}

// Output is the response for notification events.
// Construct via the builders in this package. A nil value is a no-op.
type Output = event.ContextOutput

package notification

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
)

// Output is the response a notification Hook returns, a event.CommonOutput.
// Build it with the functions in this package and refine it with its With*
// methods; nil means the hook has no opinion.
type Output = event.CommonOutput

// Context returns a context-injection-only Notification result.
func Context(text string) event.CommonOutput {
	return event.ContextOutput(event.Notification, text)
}

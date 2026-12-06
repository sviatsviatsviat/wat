package sessionstart

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
)

// Context returns a context-injection-only SessionStart result.
func Context(text string) Output {
	return event.ContextResult(text)
}

// Output is the response for SessionStart events.
// Construct via the builders in this package. A nil value is a no-op.
type Output = event.ContextOutput

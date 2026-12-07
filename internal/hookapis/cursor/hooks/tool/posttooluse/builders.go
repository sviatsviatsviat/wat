package posttooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
)

// Output is the response a posttooluse Hook returns, a event.PostToolOutput.
// Build it with the functions in this package.
type Output = event.PostToolOutput

// Context returns a context-injection-only PostTool result.
func Context(text string) Output {
	return event.PostToolContext(text)
}

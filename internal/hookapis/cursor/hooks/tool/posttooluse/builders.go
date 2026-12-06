package posttooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
)

// Output is the response a posttooluse Hook returns, a event.PostToolOutput.
// Build it with the functions in this package and refine it with its With*
// methods; nil means the hook has no opinion.
type Output = event.PostToolOutput

// Context returns a context-injection-only PostTool result.
func Context(text string) Output {
	return event.PostToolContext(text)
}

// Noop returns an empty response (silent stdout). Prefer returning nil from a
// hook unless chaining With* methods.
func Noop() Output {
	return event.NoopPostTool()
}

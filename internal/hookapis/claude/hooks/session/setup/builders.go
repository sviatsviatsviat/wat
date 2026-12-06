package setup

import "github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"

// Context returns a context-injection-only Setup result.
func Context(text string) Output {
	return setupFields{additionalContext: text}.WithCommon(event.Common{})
}

// Noop returns an empty response (silent stdout).
func Noop() Output {
	return output{}
}

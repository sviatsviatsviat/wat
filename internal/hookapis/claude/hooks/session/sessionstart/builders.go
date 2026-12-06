package sessionstart

import "github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"

// Context returns a context-injection-only SessionStart result.
func Context(text string) Output {
	return sessionStartFields{additionalContext: text}.WithCommon(event.Common{})
}

// Noop returns an empty response (silent stdout).
func Noop() Output {
	return output{}
}

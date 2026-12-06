package sessionstart

// Context returns a context-injection-only SessionStart result.
func Context(text string) Output {
	return sessionStartFields{additionalContext: text}.response()
}

// Noop returns an empty response (silent stdout).
func Noop() Output {
	return output{}
}

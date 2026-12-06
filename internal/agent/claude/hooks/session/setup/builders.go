package setup

// Context returns a context-injection-only Setup result.
func Context(text string) Output {
	return output{additionalContext: text}
}

// Noop returns an empty response (silent stdout).
func Noop() Output {
	return output{}
}

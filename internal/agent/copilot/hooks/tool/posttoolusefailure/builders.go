package posttoolusefailure

// Context returns recovery guidance for PostToolUseFailure events.
func Context(text string) Output {
	return output{context: text}
}

// Noop returns an empty response (silent stdout).
func Noop() Output {
	return output{}
}

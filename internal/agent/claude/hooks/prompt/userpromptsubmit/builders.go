package userpromptsubmit

// Context returns a non-blocking context-injection result.
func Context(text string) Output {
	return output{additionalContext: text}
}

// Block returns a block result with an agent-facing reason.
func Block(reason string) Output {
	return output{block: true, reason: reason}
}

// Noop returns an empty response (silent stdout).
func Noop() Output {
	return output{}
}

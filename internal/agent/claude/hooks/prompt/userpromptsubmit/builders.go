package userpromptsubmit

// Context returns a non-blocking context-injection result.
func Context(text string) Output {
	return results{}.Context(text)
}

// Block returns a block result with an agent-facing reason.
func Block(reason string) Output {
	return results{}.Block(reason)
}

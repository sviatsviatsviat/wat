package posttooluse

// Context returns a context-injection-only PostToolUse result.
func Context(text string) Output {
	return results{}.Context(text)
}

// Block returns a block result with an agent-facing reason.
func Block(reason string) Output {
	return results{}.Block(reason)
}

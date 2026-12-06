package posttooluse

// Context returns a context-injection-only PostToolUse result.
func Context(text string) Output {
	return output{eventName: hookEventName, additionalContext: text}
}

// Block returns a block result with an agent-facing reason.
func Block(reason string) Output {
	return output{eventName: hookEventName, block: true, reason: reason}
}

// FailureContext returns a PostToolUseFailure-stamped context result.
func FailureContext(text string) Output {
	return output{eventName: postToolUseFailureName, additionalContext: text}
}

// FailureBlock returns a PostToolUseFailure-stamped block result.
func FailureBlock(reason string) Output {
	return output{eventName: postToolUseFailureName, block: true, reason: reason}
}

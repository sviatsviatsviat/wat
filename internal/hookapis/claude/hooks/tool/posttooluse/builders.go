package posttooluse

// Context returns a context-injection-only PostToolUse result.
func Context(text string) Output {
	return toolResponse{eventName: hookEventName, context: text}.response()
}

// FailureContext returns a PostToolUseFailure-stamped context result.
func FailureContext(text string) Output {
	return toolResponse{eventName: postToolUseFailureName, context: text}.response()
}

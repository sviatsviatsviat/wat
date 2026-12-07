package posttooluse

// Context returns a context-injection-only PostTool result.
func Context(text string) Output {
	return toolResultFields{additionalContext: text}.response()
}

package setup

// Context returns a context-injection-only Setup result.
func Context(text string) Output {
	return results{}.Context(text)
}

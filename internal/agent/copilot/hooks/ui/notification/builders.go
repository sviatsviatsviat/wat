package notification

// Context returns a context-injection-only Notification result.
func Context(text string) Output {
	return results{}.Context(text)
}

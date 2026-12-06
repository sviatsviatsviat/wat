package sessionstart

// Context returns a context-injection-only SessionStart result.
func Context(text string) Output {
	return results{}.Context(text)
}

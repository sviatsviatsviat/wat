package subagentstart

// Context returns a context-injection-only SubagentStart result.
func Context(text string) Output {
	return results{}.Context(text)
}

package precompact

// UserMessage returns a preCompact result with a user-facing message.
// Compaction cannot be blocked; the message is observational only.
func UserMessage(text string) Output {
	return output{userMessage: text}
}

// Noop returns an empty response (silent stdout).
func Noop() Output {
	return output{}
}

package precompact

// UserMessage returns a preCompact result with a user-facing message.
// Compaction cannot be blocked; the message is observational only.
func UserMessage(text string) Output {
	return compactionFields{userMessage: text}.response()
}

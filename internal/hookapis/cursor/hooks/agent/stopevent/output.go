package stopevent

// Output is the stop and subagentStop response; nil is a no-op. A follow-up
// exits 0 and becomes the next user message.
type Output struct {
	followUpMessage string
}

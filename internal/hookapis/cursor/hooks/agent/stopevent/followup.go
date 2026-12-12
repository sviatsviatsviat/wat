package stopevent

// FollowUp makes Cursor submit text as the next user message, up to hooks.json
// loop_limit; subagentStop consumes it only when status is "completed".
func FollowUp(text string) *Output {
	return stopFields{followUpMessage: text}.response()
}

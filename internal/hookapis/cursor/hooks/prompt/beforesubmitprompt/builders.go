package beforesubmitprompt

// Block blocks prompt submission with a user-facing message. Encoding writes
// continue:false and user_message with process exit 0. Cursor's
// beforeSubmitPrompt control channel is the JSON continue field; do not use
// exit 2 for this event.
func Block(userMessage string) Output {
	cont := false
	return promptFields{cont: &cont, userMessage: userMessage}.response()
}

// Noop returns an empty response (silent stdout).
func Noop() Output {
	return output{}
}

package posttoolusefailure

// Context returns recovery guidance for PostToolUseFailure events.
func Context(text string) Output {
	return failureContextFields{context: text}.response()
}

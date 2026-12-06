package userprompttransformed

// Modified returns a result that replaces the model-facing transformed prompt.
func Modified(text string) Output {
	return output{modifiedTransformedPrompt: text}
}

// Noop returns an empty response (silent stdout).
func Noop() Output {
	return output{}
}

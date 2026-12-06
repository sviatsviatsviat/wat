package userprompttransformed

// Modified returns a result that replaces the model-facing transformed prompt.
func Modified(text string) Output {
	return transformedPromptFields{modifiedTransformedPrompt: text}.response()
}

// Noop returns an empty response (silent stdout).
func Noop() Output {
	return output{}
}

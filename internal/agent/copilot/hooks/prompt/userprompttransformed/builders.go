package userprompttransformed

// Modified returns a result that replaces the model-facing transformed prompt.
func Modified(text string) Output {
	return results{}.Modified(text)
}

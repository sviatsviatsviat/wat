package posttoolfailure

// Context returns a Result that injects recovery guidance into the model's
// context.
func Context(text string) *Result { return &Result{Context: text} }

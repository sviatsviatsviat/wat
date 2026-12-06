package posttool

// Context returns a Result that injects text into the model's context.
func Context(text string) *Result { return &Result{Context: text} }

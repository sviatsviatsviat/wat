package sessionstart

// Context returns a Result that injects text into the new session's context.
func Context(text string) *Result { return &Result{Context: text} }

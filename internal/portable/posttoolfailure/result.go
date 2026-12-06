package posttoolfailure

// Result is what a PostToolFailure hook tells the agent. A nil *Result means
// no opinion and writes nothing. Build one with Context.
type Result struct {
	// Context is recovery guidance injected into the model's context. Empty
	// injects nothing. Cursor discards it, because its postToolUseFailure
	// event has no documented output fields.
	Context string
}

// Context returns a Result that injects recovery guidance into the model's
// context.
func Context(text string) *Result { return &Result{Context: text} }

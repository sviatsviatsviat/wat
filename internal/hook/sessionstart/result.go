package sessionstart

// Result is what a SessionStart hook tells the agent. A nil *Result means no
// opinion and writes nothing. Build one with Context.
type Result struct {
	// Context is text injected into the session's context. Empty injects
	// nothing.
	Context string
}

// Context returns a Result that injects text into the new session's context.
func Context(text string) *Result { return &Result{Context: text} }

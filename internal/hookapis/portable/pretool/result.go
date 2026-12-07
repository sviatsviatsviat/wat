package pretool

// Ask returns a Result that escalates the tool call to the user with reason
// where the agent supports it.
func Ask(reason string) *Result { return &Result{Reason: reason} }

// Result is what a PreTool hook tells the agent about a tool call: that the
// user must consent to it. A nil *Result means no opinion and writes nothing.
// Build one with Ask.
type Result struct {
	// Reason is the explanation shown with the question.
	Reason string
}

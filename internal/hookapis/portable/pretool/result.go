package pretool

// Ask returns a Result that escalates the tool call to the user with reason
// where the agent supports it.
func Ask(reason string) *Result { return &Result{Reason: reason} }

// Result tells the agent the user must consent to a tool call; build it with
// Ask. Nil means no opinion.
type Result struct {
	// Reason is the explanation shown with the question.
	Reason string
}

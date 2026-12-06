package pretool

// Decision is the verdict of a PreTool hook on the tool call. The zero value
// is not a verdict.
type Decision string

const (
	// DecisionAllow lets the tool call run without asking the user.
	DecisionAllow Decision = "allow"
	// DecisionDeny blocks the tool call and tells the agent why.
	DecisionDeny Decision = "deny"
	// DecisionAsk escalates the tool call to the user where the agent
	// supports it; see the package documentation for the agents that do not.
	DecisionAsk Decision = "ask"
)

// Result is what a PreTool hook tells the agent about a tool call. A nil
// *Result means no opinion and writes nothing. Build one with Allow, Deny or
// Ask: a Result whose Decision is empty or unknown makes Hook.Invoke fail.
type Result struct {
	// Decision is the verdict on the tool call.
	Decision Decision
	// Reason is the agent-facing explanation of a DecisionDeny or DecisionAsk.
	// It is ignored for DecisionAllow.
	Reason string
	// UpdatedInput, when non-nil, replaces the tool's arguments. Cursor
	// documents it for preToolUse only. The map is passed on as is and is
	// never modified.
	UpdatedInput map[string]any
}

// Allow returns a Result that lets the tool call run.
func Allow() *Result { return &Result{Decision: DecisionAllow} }

// Deny returns a Result that blocks the tool call; reason is shown to the
// agent.
func Deny(reason string) *Result { return &Result{Decision: DecisionDeny, Reason: reason} }

// Ask returns a Result that escalates the tool call to the user with reason
// where the agent supports it.
func Ask(reason string) *Result { return &Result{Decision: DecisionAsk, Reason: reason} }

// WithUpdatedInput returns a copy of r that replaces the tool's arguments with
// input; r is not modified. A nil input keeps the original arguments. r must
// not be nil.
func (r *Result) WithUpdatedInput(input map[string]any) *Result {
	c := *r
	c.UpdatedInput = input
	return &c
}

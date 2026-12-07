package posttool

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

// Context returns a Result that injects text into the model's context.
func Context(text string) *Result { return &Result{Context: text} }

// NativeOutput maps context and optional replacement output using the agent's
// builders. An empty replacement leaves the native tool output unchanged.
func NativeOutput[O common.Output](context func(string) O, withOutput func(O, string) O) func(*Result) (O, error) {
	return func(r *Result) (O, error) {
		out := context(r.Context)
		if r.UpdatedOutput != "" {
			out = withOutput(out, r.UpdatedOutput)
		}
		return out, nil
	}
}

// Result is what a PostTool hook tells the agent about a finished tool call.
// A nil *Result means no opinion and writes nothing. Build one with Context.
type Result struct {
	// Context is text injected into the model's context. Empty injects
	// nothing.
	Context string
	// UpdatedOutput, when non-empty, replaces the tool's output as the model
	// sees it. Cursor honors it only for MCP tools on postToolUse.
	UpdatedOutput string
}

// WithUpdatedOutput returns a copy of r that replaces the tool's output with
// output; r is not modified. An empty output keeps the original. r must not be
// nil.
func (r *Result) WithUpdatedOutput(output string) *Result {
	c := *r
	c.UpdatedOutput = output
	return &c
}

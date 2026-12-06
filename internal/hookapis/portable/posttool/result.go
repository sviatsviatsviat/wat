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

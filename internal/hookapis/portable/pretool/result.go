package pretool

import (
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Allow returns a Result that lets the tool call run.
func Allow() *Result { return &Result{Decision: DecisionAllow} }

// Deny returns a Result that blocks the tool call; reason is shown to the
// agent.
func Deny(reason string) *Result { return &Result{Decision: DecisionDeny, Reason: reason} }

// Ask returns a Result that escalates the tool call to the user with reason
// where the agent supports it.
func Ask(reason string) *Result { return &Result{Decision: DecisionAsk, Reason: reason} }

// Verdict returns the mapping of a PreTool result to the native output O of one
// event, given that event package's builders: allow, deny and ask build the
// output of each decision, and withInput applies updated input to it. The
// mapping fails when r.Decision is not one of the three.
func Verdict[O common.Output](allow func() O, deny, ask func(string) O, withInput func(O, map[string]any) O) func(*Result) (O, error) {
	return func(r *Result) (O, error) {
		var out O
		switch r.Decision {
		case DecisionAllow:
			out = allow()
		case DecisionDeny:
			out = deny(r.Reason)
		case DecisionAsk:
			out = ask(r.Reason)
		default:
			return out, fmt.Errorf("pretool: invalid decision %q: build the Result with Allow, Deny or Ask", r.Decision)
		}
		if r.UpdatedInput != nil {
			out = withInput(out, r.UpdatedInput)
		}
		return out, nil
	}
}

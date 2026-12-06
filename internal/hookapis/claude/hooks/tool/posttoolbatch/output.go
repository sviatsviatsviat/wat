package posttoolbatch

import "github.com/sviatsviatsviat/wat/internal/hookapis/claude"

// Output is the result for this Claude hook. A nil value leaves the decision
// to the host. A JSON block stops the agentic loop at exit 0.
type Output = claude.DecisionOutput

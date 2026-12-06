package userpromptexpansion

import "github.com/sviatsviatsviat/wat/internal/hookapis/claude"

// Output is the result for this Claude hook. A nil value leaves the decision
// to the host. A JSON decision carries an agent-facing reason at exit 0.
type Output = claude.DecisionOutput

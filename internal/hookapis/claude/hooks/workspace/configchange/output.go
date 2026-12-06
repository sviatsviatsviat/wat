package configchange

import "github.com/sviatsviatsviat/wat/internal/hookapis/claude"

// Output is the result for this Claude hook. A nil value leaves the decision
// to the host. A JSON block rejects a change except for policy_settings.
type Output = claude.DecisionOutput

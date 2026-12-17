package subagentstop

import "github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/agent/agentstop"

// Output is the response a SubagentStop hook returns, an agentstop.Output.
// Build it with FollowUp. A nil value is a no-op.
type Output = agentstop.Output

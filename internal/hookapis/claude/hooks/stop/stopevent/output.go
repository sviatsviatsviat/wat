package stopevent

import "github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"

// Output is a JSON decision for Stop and SubagentStop events. A nil response
// has no effect. Gate context and follow-up on StopHookActive to avoid loops.
type Output = event.DecisionOutput[Event]

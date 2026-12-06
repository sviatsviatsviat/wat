package pretooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
)

// Allow returns an allow verdict.
func Allow() Output {
	return toolPermissionFields{decision: event.DecisionAllow}.response()
}

// Deny returns a deny verdict with an agent-facing reason.
func Deny(reason string) Output {
	return toolPermissionFields{decision: event.DecisionDeny, reason: reason}.response()
}

// Ask returns an ask verdict with an agent-facing reason. Under Copilot
// cloud agent, "ask" is treated as "deny" because no user is available.
func Ask(reason string) Output {
	return toolPermissionFields{decision: event.DecisionAsk, reason: reason}.response()
}

// Noop returns an empty response (silent stdout).
func Noop() Output {
	return output{}
}

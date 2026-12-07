package pretooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
)

// Allow returns an allow verdict.
func Allow() Output {
	return toolDecision{decision: event.DecisionAllow}.response()
}

// Deny returns a deny verdict with an agent-facing reason.
func Deny(reason string) Output {
	return toolDecision{decision: event.DecisionDeny, reason: reason}.response()
}

// Ask returns an ask verdict with an agent-facing reason.
func Ask(reason string) Output {
	return toolDecision{decision: event.DecisionAsk, reason: reason}.response()
}

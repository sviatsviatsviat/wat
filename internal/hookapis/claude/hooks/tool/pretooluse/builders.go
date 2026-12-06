package pretooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
)

// Allow returns an allow verdict.
func Allow() Output {
	return toolDecision{decision: event.DecisionAllow}.WithCommon(event.Common{})
}

// Deny returns a deny verdict with an agent-facing reason.
func Deny(reason string) Output {
	return toolDecision{decision: event.DecisionDeny, reason: reason}.WithCommon(event.Common{})
}

// Ask returns an ask verdict with an agent-facing reason.
func Ask(reason string) Output {
	return toolDecision{decision: event.DecisionAsk, reason: reason}.WithCommon(event.Common{})
}

// Defer returns a defer verdict.
func Defer() Output {
	return toolDecision{decision: event.DecisionDefer}.WithCommon(event.Common{})
}

// Noop returns an empty response (silent stdout).
func Noop() Output {
	return output{}
}

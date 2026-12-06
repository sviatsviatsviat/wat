package pretooluse

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
)

// Allow returns an allow verdict.
func Allow() Output {
	return output{decision: event.DecisionAllow}
}

// Deny returns a deny verdict with an agent-facing reason.
func Deny(reason string) Output {
	return output{decision: event.DecisionDeny, reason: reason}
}

// Ask returns an ask verdict with an agent-facing reason.
func Ask(reason string) Output {
	return output{decision: event.DecisionAsk, reason: reason}
}

// Defer returns a defer verdict.
func Defer() Output {
	return output{decision: event.DecisionDefer}
}

// Noop returns an empty response (silent stdout).
func Noop() Output {
	return output{}
}

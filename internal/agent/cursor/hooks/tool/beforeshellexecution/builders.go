package beforeshellexecution

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/event"
)

// Output is the response a beforeshellexecution Hook returns, a event.PermissionOutput.
// Build it with the functions in this package and refine it with its With*
// methods; nil means the hook has no opinion.
type Output = event.PermissionOutput

// Allow returns an allow verdict.
func Allow() Output {
	return event.AllowPermission()
}

// Deny returns a deny verdict with an agent-facing message and typically
// PermissionDenyExit. Event-specific builders may use user_message and exit 0.
func Deny(agentMessage string) Output {
	return event.DenyPermission(agentMessage)
}

// Ask returns an ask verdict with an agent-facing message. Enforcement is
// event-specific: beforeShellExecution and beforeMCPExecution escalate to the
// user; preToolUse accepts ask but does not enforce it today.
func Ask(agentMessage string) Output {
	return event.AskPermission(agentMessage)
}

// Noop returns an empty response (silent stdout). Prefer returning nil from a
// hook unless chaining With* methods.
func Noop() Output {
	return event.NoopPermission()
}

package pretooluse

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/event"
)

// Output is the response a pretooluse Hook returns, a event.PermissionOutput.
// Build it with the functions in this package and refine it with its With*
// methods; nil means the hook has no opinion.
type Output = event.PermissionOutput

// Allow returns an allow verdict.
func Allow() Output {
	return event.AllowPermission()
}

// Deny returns a deny verdict with an agent-facing message.
func Deny(agentMessage string) Output {
	return event.DenyPermission(agentMessage)
}

// Ask encodes permission "ask" with an agent-facing message. Cursor's
// preToolUse schema accepts "ask" but does not enforce it today, so the
// host will not escalate to the user. Prefer Allow or Deny.
func Ask(agentMessage string) Output {
	return event.AskPermission(agentMessage)
}

// Noop returns an empty response (silent stdout). Prefer returning nil from a
// hook unless chaining With* methods.
func Noop() Output {
	return event.NoopPermission()
}

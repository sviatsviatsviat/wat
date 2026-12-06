package beforereadfile

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/event"
)

// Output is the response a beforereadfile Hook returns, a event.PermissionOutput.
// Build it with the functions in this package and refine it with its With*
// methods; nil means the hook has no opinion.
type Output = event.PermissionOutput

// Allow returns an allow verdict.
func Allow() Output {
	return event.AllowPermission()
}

// Deny returns a deny verdict with a user-facing message. Cursor's beforeReadFile
// schema accepts permission and user_message only; the message is emitted as
// user_message with process exit 0 so the host applies the JSON permission
// field instead of treating exit 2 stdout as the message body.
func Deny(userMessage string) Output {
	return event.DenyPermissionUserMessage(userMessage)
}

// SoftDeny returns the same encoding as Deny. Cursor's beforeReadFile schema
// has no "ask" value; SoftDeny exists so authors do not reach for a prompt API.
func SoftDeny(userMessage string) Output {
	return event.DenyPermissionUserMessage(userMessage)
}

// Noop returns an empty response (silent stdout). Prefer returning nil from a
// hook unless chaining With* methods.
func Noop() Output {
	return event.NoopPermission()
}

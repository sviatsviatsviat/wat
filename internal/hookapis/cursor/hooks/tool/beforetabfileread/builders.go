package beforetabfileread

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
)

// Output is the response a beforetabfileread Hook returns, a event.PermissionOutput.
// Build it with the functions in this package and refine it with its With*
// methods; nil means the hook has no opinion.
type Output = event.PermissionOutput

// Allow returns an allow verdict encoded as permission only.
func Allow() event.PermissionOutput {
	return event.PermissionOnlyAllow()
}

// Deny returns a deny verdict encoded as permission only with process exit 0.
func Deny() event.PermissionOutput {
	return event.PermissionOnlyDeny()
}

// Noop returns an empty response (silent stdout).
func Noop() event.PermissionOutput {
	return event.NoopPermission()
}

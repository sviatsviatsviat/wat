package beforetabfileread

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/event"
)

// Output is the response a beforetabfileread Hook returns, a event.PermissionOutput.
// Build it with the functions in this package and refine it with its With*
// methods; nil means the hook has no opinion.
type Output = event.PermissionOutput

// Allow returns an allow verdict encoded as permission only.
func Allow() Output {
	return results{}.Allow()
}

// Deny returns a deny verdict encoded as permission only with process exit 0.
func Deny() Output {
	return results{}.Deny()
}

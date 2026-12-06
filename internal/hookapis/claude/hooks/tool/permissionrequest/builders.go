package permissionrequest

import "github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"

// Allow returns an allow verdict.
func Allow() Output {
	return permissionResponse{behavior: "allow"}.WithCommon(event.Common{})
}

// Deny returns a deny verdict with a permission message.
func Deny(message string) Output {
	return permissionResponse{behavior: "deny", message: message}.WithCommon(event.Common{})
}

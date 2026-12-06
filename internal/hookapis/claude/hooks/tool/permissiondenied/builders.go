package permissiondenied

import "github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"

// Retry returns a retry-requested PermissionDenied result.
func Retry() Output {
	return retryFields{retry: true}.WithCommon(event.Common{})
}

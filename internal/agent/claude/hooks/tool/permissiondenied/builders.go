package permissiondenied

// Retry returns a retry-requested PermissionDenied result.
func Retry() Output {
	return output{retry: true}
}

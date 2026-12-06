package permissionrequest

// Allow returns an allow verdict.
func Allow() Output {
	return results{}.Allow()
}

// Deny returns a deny verdict with a permission message.
func Deny(message string) Output {
	return results{}.Deny(message)
}

package permissionrequest

// Allow returns an allow verdict.
func Allow() Output {
	return output{behavior: "allow"}
}

// Deny returns a deny verdict with a permission message.
func Deny(message string) Output {
	return output{behavior: "deny", message: message}
}

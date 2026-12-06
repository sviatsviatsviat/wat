package pretooluse

// Allow returns an allow verdict.
func Allow() Output {
	return results{}.Allow()
}

// Deny returns a deny verdict with an agent-facing reason.
func Deny(reason string) Output {
	return results{}.Deny(reason)
}

// Ask returns an ask verdict with an agent-facing reason.
func Ask(reason string) Output {
	return results{}.Ask(reason)
}

// Defer returns a defer verdict.
func Defer() Output {
	return results{}.Defer()
}

package pretooluse

// Allow returns an allow verdict.
func Allow() Output {
	return results{}.Allow()
}

// Deny returns a deny verdict with an agent-facing reason.
func Deny(reason string) Output {
	return results{}.Deny(reason)
}

// Ask returns an ask verdict with an agent-facing reason. Under Copilot
// cloud agent, "ask" is treated as "deny" because no user is available.
func Ask(reason string) Output {
	return results{}.Ask(reason)
}

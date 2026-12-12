package pretooluse

// Ask returns an ask verdict with an agent-facing reason. Under Copilot
// cloud agent, "ask" is treated as "deny" because no user is available.
func Ask(reason string) *Output {
	return toolPermissionFields{reason: reason}.response()
}

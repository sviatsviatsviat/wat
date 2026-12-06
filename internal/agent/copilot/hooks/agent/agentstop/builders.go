package agentstop

// FollowUp blocks completion and feeds reason back to the agent.
// Callers should skip FollowUp when Event.StopHookActive is true to avoid
// continuation loops.
func FollowUp(reason string) Output {
	return output{reason: reason}
}

// Noop returns an empty response (silent stdout). Prefer returning nil from a
// hook unless chaining With* methods.
func Noop() Output {
	return output{}
}

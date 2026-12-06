package agentstop

// FollowUp blocks completion and feeds reason back to the agent.
// Callers should skip FollowUp when Event.StopHookActive is true to avoid
// continuation loops.
func FollowUp(reason string) Output {
	return agentStopFields{reason: reason}.response()
}

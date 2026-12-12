package agentstop

// FollowUp blocks completion and feeds reason back to the agent. Skip it when
// Event.StopHookActive is true; Copilot also caps consecutive blocks.
func FollowUp(reason string) *Output {
	return agentStopFields{reason: reason}.response()
}

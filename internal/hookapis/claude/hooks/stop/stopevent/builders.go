package stopevent

// FollowUp blocks completion and feeds reason back to Claude; gate on
// StopHookActive first. Every Stop hook still runs, and reasons are joined.
func FollowUp(reason string) *Output {
	return FollowUpFor(hookEventName, reason)
}

// FollowUpFor is FollowUp for the hook event named eventName.
func FollowUpFor(eventName, reason string) *Output {
	return followUpFields{eventName: eventName, reason: reason}.response()
}

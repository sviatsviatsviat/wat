package stopevent

// FollowUp blocks completion with decision "block" and feeds reason back
// to Claude. Gate on StopHookActive before returning FollowUp. A FollowUp does
// not end the hook chain: every Stop hook runs and their reasons are joined in
// hook order.
func FollowUp(reason string) Output {
	return FollowUpFor(hookEventName, reason)
}

// FollowUpFor is FollowUp for the hook event named eventName.
func FollowUpFor(eventName, reason string) Output {
	return followUpFields{eventName: eventName, reason: reason}.response()
}

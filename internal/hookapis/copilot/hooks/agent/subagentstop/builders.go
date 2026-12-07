package subagentstop

// FollowUp blocks completion and feeds reason back to the subagent.
// A valid block decision wins over ModifiedResponse on the same output.
func FollowUp(reason string) Output {
	return subagentStopFields{reason: reason}.response()
}

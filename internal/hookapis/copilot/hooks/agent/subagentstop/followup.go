package subagentstop

// FollowUp forces another subagent turn with reason, by a "block" decision,
// which wins over ModifiedResponse on the same output.
func FollowUp(reason string) *Output {
	return subagentStopFields{reason: reason}.response()
}

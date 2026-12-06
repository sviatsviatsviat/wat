package stop

// FollowUp returns a Result that blocks the stop and gives the agent text as
// its next instruction.
func FollowUp(text string) *Result { return &Result{FollowUp: text} }

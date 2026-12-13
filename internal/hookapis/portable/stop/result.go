package stop

import "github.com/sviatsviatsviat/wat/internal/hookapis/portable/adapt"

// FollowUp returns a Result that blocks the stop and gives the agent text as
// its next instruction.
func FollowUp(text string) *Result { return &Result{FollowUp: text} }

// Result is what a Stop or SubagentStop hook tells the agent. A nil *Result
// means no opinion and writes nothing. Build one with FollowUp.
type Result struct {
	adapt.Unsent
	// FollowUp is the instruction that blocks completion and makes the agent
	// continue. Empty asks for nothing.
	FollowUp string
}

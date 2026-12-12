package subagentstop

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/stop/stopevent"
)

// Output is the response a subagentstop Hook returns, a stopevent.Output.
// Build it with the functions in this package.
type Output = stopevent.Output

// FollowUp blocks completion with decision "block" and feeds reason back
// to Claude. Gate on StopHookActive before returning FollowUp.
func FollowUp(reason string) *Output {
	return stopevent.FollowUpFor(hookEventName, reason)
}

package subagentstop

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/stopevent"
)

// Output is the response a subagentstop Hook returns, a stopevent.Output.
// Build it with FollowUp. A nil value means the hook has no opinion.
type Output = stopevent.Output

// FollowUp makes Cursor submit text as the next user message, up to hooks.json
// loop_limit, only when the subagent's status is "completed".
func FollowUp(text string) *Output {
	return stopevent.FollowUp(text)
}

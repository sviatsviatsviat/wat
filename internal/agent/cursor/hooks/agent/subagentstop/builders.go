package subagentstop

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/agent/stopevent"
)

// Output is the response a subagentstop Hook returns, a stopevent.Output.
// Build it with the functions in this package and refine it with its With*
// methods; nil means the hook has no opinion.
type Output = stopevent.Output

// FollowUp emits followup_message so Cursor auto-submits text as the next
// user message. For subagentStop, Cursor only consumes the message when the
// input status is "completed". For stop, a non-empty message is always
// eligible. Auto follow-ups are limited by hooks.json loop_limit (default 5;
// null means unlimited); see Event.LoopCount. That option is not an SDK field.
func FollowUp(text string) Output {
	return stopevent.FollowUp(text)
}

// Noop returns an empty response (silent stdout). Prefer returning nil from a
// hook unless chaining.
func Noop() Output {
	return stopevent.Noop()
}

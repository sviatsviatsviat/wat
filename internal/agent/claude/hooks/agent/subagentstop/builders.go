package subagentstop

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/stop/stopevent"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
)

// Output is the response a subagentstop Hook returns, a stopevent.Output.
// Build it with the functions in this package and refine it with its With*
// methods; nil means the hook has no opinion.
type Output = stopevent.Output

// Context injects additionalContext that continues the Claude turn
// (same stop_hook_active loop protection as FollowUp). Gate on
// StopHookActive before returning Context.
func Context(text string) Output {
	return stopevent.NewResults(event.SubagentStop).Context(text)
}

// FollowUp blocks completion with decision "block" and feeds reason back
// to Claude. Gate on StopHookActive before returning FollowUp.
func FollowUp(reason string) Output {
	return stopevent.NewResults(event.SubagentStop).FollowUp(reason)
}

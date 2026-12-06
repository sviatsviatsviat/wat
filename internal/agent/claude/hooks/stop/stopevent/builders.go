package stopevent

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
)

// Context injects additionalContext that continues the Claude turn
// (same stop_hook_active loop protection as FollowUp). Gate on
// StopHookActive before returning Context.
func Context(text string) Output {
	return NewResults(event.Stop).Context(text)
}

// FollowUp blocks completion with decision "block" and feeds reason back
// to Claude. Gate on StopHookActive before returning FollowUp.
func FollowUp(reason string) Output {
	return NewResults(event.Stop).FollowUp(reason)
}

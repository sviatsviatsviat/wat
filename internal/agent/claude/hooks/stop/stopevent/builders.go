package stopevent

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
)

// Context injects additionalContext that continues the Claude turn
// (same stop_hook_active loop protection as FollowUp). Gate on
// StopHookActive before returning Context.
func Context(text string) Output {
	return ContextFor(event.Stop, text)
}

// FollowUp blocks completion with decision "block" and feeds reason back
// to Claude. Gate on StopHookActive before returning FollowUp.
func FollowUp(reason string) Output {
	return FollowUpFor(event.Stop, reason)
}

// ContextFor is Context for the hook event named eventName, the
// hookEventName that the response carries. The SubagentStop package uses it
// to share this event's output with its own name.
func ContextFor(eventName, text string) Output {
	return output{eventName: eventName, additionalContext: text}
}

// FollowUpFor is FollowUp for the hook event named eventName; see ContextFor.
func FollowUpFor(eventName, reason string) Output {
	return output{eventName: eventName, block: true, reason: reason}
}

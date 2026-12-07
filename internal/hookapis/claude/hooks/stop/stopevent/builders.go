package stopevent

import "github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"

// Context injects additionalContext that continues the Claude turn
// (same stop_hook_active loop protection as FollowUp). Gate on
// StopHookActive before returning Context.
func Context(text string) Output {
	return ContextFor(hookEventName, text)
}

// FollowUp blocks completion with decision "block" and feeds reason back
// to Claude. Gate on StopHookActive before returning FollowUp. A FollowUp does
// not end the hook chain: every Stop hook runs and their reasons are joined in
// hook order. Only WithContinue(false) ends the chain.
func FollowUp(reason string) Output {
	return FollowUpFor(hookEventName, reason)
}

// ContextFor is Context for the hook event named eventName, the
// hookEventName that the response carries. The SubagentStop package uses it
// to share this event's output with its own name.
func ContextFor(eventName, text string) Output {
	return event.ContextDecision[Event](eventName, text)
}

// FollowUpFor is FollowUp for the hook event named eventName; see ContextFor.
func FollowUpFor(eventName, reason string) Output {
	return event.FollowUpDecision[Event](eventName, reason)
}

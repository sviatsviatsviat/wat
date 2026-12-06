package stopevent

// FollowUp emits followup_message so Cursor auto-submits text as the next
// user message. For subagentStop, Cursor only consumes the message when the
// input status is "completed". For stop, a non-empty message is always
// eligible. Auto follow-ups are limited by hooks.json loop_limit (default 5;
// null means unlimited); see Event.LoopCount. That option is not an SDK field.
func FollowUp(text string) Output {
	return stopFields{followUpMessage: text}.response()
}

// Noop returns an empty response (silent stdout). Prefer returning nil from a
// hook unless chaining.
func Noop() Output {
	return output{}
}

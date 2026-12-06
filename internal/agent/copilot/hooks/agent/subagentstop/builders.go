package subagentstop

// FollowUp blocks completion and feeds reason back to the subagent.
// A valid block decision wins over ModifiedResponse on the same output.
func FollowUp(reason string) Output {
	return output{reason: reason}
}

// ModifiedResponse replaces the response returned to the parent when the
// subagent is allowed to complete. Not applicable to AgentStop.
func ModifiedResponse(text string) Output {
	return output{modifiedResponse: text}
}

// Noop returns an empty response (silent stdout). Prefer returning nil from a
// hook unless chaining With* methods.
func Noop() Output {
	return output{}
}

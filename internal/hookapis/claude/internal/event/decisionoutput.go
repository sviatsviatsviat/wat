package event

type decisionOutput[E any] struct {
	CommonState[decisionOutput[E], decisionOutputFields[E], DecisionOutput[E]]
}

// IsZero reports whether this hook response is empty.
func (o decisionOutput[E]) IsZero() bool {
	return o.Common.IsZero() && o.Fields.IsZero()
}

// Stop reports whether remaining handlers should be skipped: continue:false
// always ends the chain, and a block does too unless it came from
// FollowUpDecision, whose block only keeps the agent working.
func (o decisionOutput[E]) Stop() bool {
	return o.Common.Stop() || (o.Fields.Block && !o.Fields.blockContinues)
}

// WithAdditionalContext injects model context.
func (o decisionOutput[E]) WithAdditionalContext(text string) DecisionOutput[E] {
	o.Fields.Context = text
	return o
}

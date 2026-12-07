package pretooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the response for this hook event.
// Construct via the builders in this package and With* methods. A nil value is a no-op.
type Output interface {
	common.Output
	// WithUpdatedInput replaces tool arguments when set.
	WithUpdatedInput(input map[string]any) Output
	// WithAdditionalContext injects model context.
	WithAdditionalContext(text string) Output
	event.CommonSetters[toolDecision, Output]
}

type output struct {
	event.CommonState[output, toolDecision, Output]
}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Common.IsZero() && o.Fields.decision == "" && o.Fields.reason == "" &&
		o.Fields.updatedInput == nil && o.Fields.additionalContext == ""
}

// Stop reports whether remaining handlers should be skipped.
func (o output) Stop() bool {
	return o.Common.Stop() || o.Fields.decision == event.DecisionDeny
}

// WithUpdatedInput replaces tool arguments when set.
func (o output) WithUpdatedInput(input map[string]any) Output {
	o.Fields.updatedInput = input
	return o
}

// WithAdditionalContext injects model context.
func (o output) WithAdditionalContext(text string) Output {
	o.Fields.additionalContext = text
	return o
}

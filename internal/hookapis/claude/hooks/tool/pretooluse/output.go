package pretooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the response for PreToolUse events.
// Construct via the builders in this package and WithUpdatedInput. A nil value
// is a no-op.
type Output interface {
	common.Output
	isOutput()
	// WithUpdatedInput returns a copy that replaces the tool's input.
	WithUpdatedInput(input map[string]any) Output
}

type output struct {
	common.ResponseState[output, toolDecision]
}

func (output) isOutput() {}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Fields.decision == "" && o.Fields.reason == "" && o.Fields.updatedInput == nil
}

// Stop reports whether remaining handlers should be skipped.
func (o output) Stop() bool { return o.Fields.decision == event.DecisionDeny }

// WithUpdatedInput replaces the tool input before it runs.
func (o output) WithUpdatedInput(input map[string]any) Output {
	o.Fields.updatedInput = input
	return o
}

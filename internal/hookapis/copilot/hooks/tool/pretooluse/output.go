package pretooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
)

// Output is the response for PreToolUse events.
// Construct via the builders in this package and WithModifiedArgs. A nil value is a no-op.
type Output interface {
	common.Output
	isOutput()
	// WithModifiedArgs replaces tool arguments when set.
	WithModifiedArgs(args map[string]any) Output
}

type output struct {
	common.ResponseState[output, toolPermissionFields]
}

func (output) isOutput() {}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Fields.decision == "" && o.Fields.reason == "" && o.Fields.modifiedArgs == nil
}

// WithModifiedArgs replaces tool arguments when set.
func (o output) WithModifiedArgs(args map[string]any) Output {
	o.Fields.modifiedArgs = args
	return o
}

// Stop reports whether remaining handlers should be skipped.
func (o output) Stop() bool {
	return o.Fields.decision == event.DecisionDeny
}

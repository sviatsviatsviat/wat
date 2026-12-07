package posttooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the response for PostToolUse events.
// Construct via the builders in this package and WithModifiedResult. A nil value is a no-op.
type Output interface {
	common.Output
	isOutput()
	// WithModifiedResult replaces the tool result text when set.
	WithModifiedResult(result string) Output
}

type output struct {
	common.ResponseState[output, toolResultFields]
}

func (output) isOutput() {}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Fields.modifiedResult == "" && o.Fields.additionalContext == ""
}

// WithModifiedResult replaces the tool result text when set.
func (o output) WithModifiedResult(result string) Output {
	o.Fields.modifiedResult = result
	return o
}

// Stop reports whether remaining handlers should be skipped.
func (o output) Stop() bool {
	return false
}

package posttooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the response for PostToolUse and PostToolUseFailure events.
// Construct via the builders in this package and WithUpdatedToolOutput. A nil
// value is a no-op.
type Output interface {
	common.Output
	isOutput()
	// WithUpdatedToolOutput returns a copy that replaces the tool's output.
	WithUpdatedToolOutput(output any) Output
}

type output struct {
	common.ResponseState[output, toolResponse]
}

func (output) isOutput() {}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool { return o.Fields.context == "" && o.Fields.updatedToolOutput == nil }

// Stop reports whether remaining handlers should be skipped.
func (o output) Stop() bool { return false }

// WithUpdatedToolOutput replaces the tool's output as the model sees it.
func (o output) WithUpdatedToolOutput(output any) Output {
	o.Fields.updatedToolOutput = common.CloneJSONValue(output)
	return o
}

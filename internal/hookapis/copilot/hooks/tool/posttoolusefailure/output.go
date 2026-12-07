package posttoolusefailure

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the response for PostToolUseFailure events.
// Construct via the builders in this package. A nil value is a no-op.
type Output interface {
	common.Output
	isOutput()
}

type output struct {
	common.ResponseState[output, failureContextFields]
}

func (output) isOutput() {}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Fields.context == ""
}

// Stop reports whether remaining handlers should be skipped.
func (o output) Stop() bool {
	return false
}

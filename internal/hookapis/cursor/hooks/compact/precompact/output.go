package precompact

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the response for preCompact events.
// Construct via the builders in this package. A nil value is a no-op.
type Output interface {
	common.Output
	isOutput()
}

type output struct {
	common.ResponseState[output, compactionFields]
}

func (output) isOutput() {}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Fields.userMessage == ""
}

// Stop reports whether remaining handlers should be skipped.
func (o output) Stop() bool {
	return false
}

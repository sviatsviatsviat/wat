package stopevent

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the response for stop and subagentStop events.
// Construct via the builders in this package. A nil value is a no-op.
//
// A non-empty followup_message is encoded with exit 0. Cursor submits that
// text as the next user message, subject to hooks.json loop_limit.
type Output interface {
	common.Output
	isOutput()
}

type output struct {
	common.ResponseState[output, stopFields]
}

func (output) isOutput() {}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Fields.followUpMessage == ""
}

// Stop reports whether remaining handlers should be skipped.
func (o output) Stop() bool {
	return false
}

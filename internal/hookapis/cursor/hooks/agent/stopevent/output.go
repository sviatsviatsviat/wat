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

func (o output) IsZero() bool {
	return o.Fields.followUpMessage == ""
}

func (o output) Stop() bool {
	return false
}

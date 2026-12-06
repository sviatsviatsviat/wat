package posttoolusefailure

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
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

type failureContextFields struct {
	context string
}

func (f failureContextFields) response() output {
	return output{common.ResponseState[output, failureContextFields]{Fields: f}}
}

func (output) isOutput() {}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Fields.context == ""
}

// EncodeFields renders this output as Copilot stdout JSON.
func (f failureContextFields) EncodeFields() ([]byte, int, error) {
	if f.context == "" {
		return nil, 0, nil
	}
	return []byte(f.context), event.WarnExit, nil
}

// MergeFields folds the response fields for this event.
func (f failureContextFields) MergeFields(b failureContextFields) (common.Output, []string, error) {
	return failureContextFields{
		context: common.JoinContextStrings(f.context, b.context),
	}.response(), nil, nil
}

// Stop reports whether remaining handlers should be skipped.
func (o output) Stop() bool {
	return false
}

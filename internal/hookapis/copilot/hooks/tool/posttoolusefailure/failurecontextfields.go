package posttoolusefailure

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
)

type failureContextFields struct {
	context string
}

func (f failureContextFields) response() output {
	return output{common.ResponseState[output, failureContextFields]{Fields: f}}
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

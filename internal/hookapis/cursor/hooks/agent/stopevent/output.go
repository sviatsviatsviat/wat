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

type stopFields struct {
	followUpMessage string
}

func (f stopFields) response() output {
	return output{common.ResponseState[output, stopFields]{Fields: f}}
}

func (output) isOutput() {}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Fields.followUpMessage == ""
}

// EncodeFields renders this output as Cursor stdout JSON.
func (f stopFields) EncodeFields() ([]byte, int, error) {
	if f.followUpMessage == "" {
		return nil, 0, nil
	}
	out := map[string]any{"followup_message": f.followUpMessage}
	return common.EncodeJSON(out, 0)
}

// MergeFields folds the response fields for this event.
func (f stopFields) MergeFields(b stopFields) (common.Output, []string, error) {
	var warnings []string
	followUpMessage, w := common.TakeLastString("followUpMessage", f.followUpMessage, b.followUpMessage)
	if w != "" {
		warnings = append(warnings, w)
	}
	return stopFields{followUpMessage: followUpMessage}.response(), warnings, nil
}

// Stop reports whether remaining handlers should be skipped.
func (o output) Stop() bool {
	return false
}

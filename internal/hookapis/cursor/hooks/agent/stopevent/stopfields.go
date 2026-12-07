package stopevent

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type stopFields struct {
	followUpMessage string
}

func (f stopFields) response() output {
	return output{common.ResponseState[output, stopFields]{Fields: f}}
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
	followUpMessage := common.JoinReasons(f.followUpMessage, b.followUpMessage)
	return stopFields{followUpMessage: followUpMessage}.response(), nil, nil
}

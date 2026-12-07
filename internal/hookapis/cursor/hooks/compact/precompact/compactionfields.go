package precompact

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type compactionFields struct {
	userMessage string
}

func (f compactionFields) response() output {
	return output{common.ResponseState[output, compactionFields]{Fields: f}}
}

// EncodeFields renders this output as Cursor stdout JSON.
func (f compactionFields) EncodeFields() ([]byte, int, error) {
	if f.userMessage == "" {
		return nil, 0, nil
	}
	out := map[string]any{"user_message": f.userMessage}
	return common.EncodeJSON(out, 0)
}

// MergeFields folds the response fields for this event.
func (f compactionFields) MergeFields(b compactionFields) (common.Output, []string, error) {
	var warnings []string
	userMessage, w := common.TakeLastString("userMessage", f.userMessage, b.userMessage)
	if w != "" {
		warnings = append(warnings, w)
	}
	return compactionFields{userMessage: userMessage}.response(), warnings, nil
}

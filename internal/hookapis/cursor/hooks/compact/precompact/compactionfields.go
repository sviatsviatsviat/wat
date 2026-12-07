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
	return common.EncodeStringField("user_message", f.userMessage)
}

// MergeFields folds the response fields for this event.
func (f compactionFields) MergeFields(b compactionFields) (common.Output, []string, error) {
	userMessage, w := common.TakeLastString("userMessage", f.userMessage, b.userMessage)
	return compactionFields{userMessage: userMessage}.response(), common.Warnings(w), nil
}

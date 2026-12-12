package stopevent

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type stopFields struct {
	followUpMessage string
}

func (f stopFields) response() *Output {
	return &Output{common.ResponseState[*Output, stopFields]{Fields: f}}
}

func (f stopFields) EncodeFields() ([]byte, int, error) {
	return common.EncodeStringField("followup_message", f.followUpMessage)
}

func (f stopFields) MergeFields(b stopFields) (common.Output, []string, error) {
	followUpMessage := common.JoinReasons(f.followUpMessage, b.followUpMessage)
	return stopFields{followUpMessage: followUpMessage}.response(), nil, nil
}

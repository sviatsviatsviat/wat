package event

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type contextOutputFields struct {
	additionalContext string
}

func (f contextOutputFields) response() contextOutput {
	return contextOutput{common.ResponseState[contextOutput, contextOutputFields]{Fields: f}}
}

// EncodeFields renders this output as Copilot stdout JSON.
func (f contextOutputFields) EncodeFields() ([]byte, int, error) {
	return EncodeAdditionalContext(f.additionalContext)
}

// MergeFields folds the response fields for this event.
func (f contextOutputFields) MergeFields(b contextOutputFields) (common.Output, []string, error) {
	return contextOutputFields{
		additionalContext: common.JoinContextStrings(f.additionalContext, b.additionalContext),
	}.response(), nil, nil
}

package userprompttransformed

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type transformedPromptFields struct {
	modifiedTransformedPrompt string
}

func (f transformedPromptFields) response() output {
	return output{common.ResponseState[output, transformedPromptFields]{Fields: f}}
}

// EncodeFields renders this output as Copilot stdout JSON.
func (f transformedPromptFields) EncodeFields() ([]byte, int, error) {
	return common.EncodeStringField("modified_transformed_prompt", f.modifiedTransformedPrompt)
}

// MergeFields folds the response fields for this event.
func (f transformedPromptFields) MergeFields(b transformedPromptFields) (common.Output, []string, error) {
	modified, warn := common.TakeLastString("modified_transformed_prompt", f.modifiedTransformedPrompt, b.modifiedTransformedPrompt)
	return transformedPromptFields{modifiedTransformedPrompt: modified}.response(), common.Warnings(warn), nil
}

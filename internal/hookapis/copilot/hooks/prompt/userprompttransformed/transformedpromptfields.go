package userprompttransformed

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

type transformedPromptFields struct {
	modifiedTransformedPrompt string
}

func (f transformedPromptFields) response() output {
	return output{common.ResponseState[output, transformedPromptFields]{Fields: f}}
}

// EncodeFields renders this output as Copilot stdout JSON.
func (f transformedPromptFields) EncodeFields() ([]byte, int, error) {
	if f.modifiedTransformedPrompt == "" {
		return nil, 0, nil
	}
	b, err := json.Marshal(map[string]any{
		"modified_transformed_prompt": f.modifiedTransformedPrompt,
	})
	return b, 0, err
}

// MergeFields folds the response fields for this event.
func (f transformedPromptFields) MergeFields(b transformedPromptFields) (common.Output, []string, error) {
	modified, warn := common.TakeLastString("modified_transformed_prompt", f.modifiedTransformedPrompt, b.modifiedTransformedPrompt)
	var warnings []string
	if warn != "" {
		warnings = append(warnings, warn)
	}
	return transformedPromptFields{modifiedTransformedPrompt: modified}.response(), warnings, nil
}

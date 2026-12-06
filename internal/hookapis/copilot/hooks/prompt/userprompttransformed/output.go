package userprompttransformed

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the response for UserPromptTransformed events.
// Construct via the builders in this package and With* methods. A nil value is a no-op.
type Output interface {
	common.Output
	isOutput()
	// WithModifiedTransformedPrompt replaces the model-facing transformed prompt when set.
	WithModifiedTransformedPrompt(text string) Output
}

type output struct {
	common.ResponseState[output, transformedPromptFields]
}

type transformedPromptFields struct {
	modifiedTransformedPrompt string
}

func (f transformedPromptFields) response() output {
	return output{common.ResponseState[output, transformedPromptFields]{Fields: f}}
}

func (output) isOutput() {}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Fields.modifiedTransformedPrompt == ""
}

// WithModifiedTransformedPrompt replaces the model-facing transformed prompt when set.
func (o output) WithModifiedTransformedPrompt(text string) Output {
	o.Fields.modifiedTransformedPrompt = text
	return o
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

// Stop reports whether remaining handlers should be skipped.
func (o output) Stop() bool {
	return false
}

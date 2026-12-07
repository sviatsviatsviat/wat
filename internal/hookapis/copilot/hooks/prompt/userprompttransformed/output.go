package userprompttransformed

import (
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

// Stop reports whether remaining handlers should be skipped.
func (o output) Stop() bool {
	return false
}

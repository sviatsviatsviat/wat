package posttooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the response for PostToolUse and PostToolUseFailure events.
// Construct via the Context builder of posttooluse or posttoolusefailure and With* methods.
// A nil value is a no-op.
type Output interface {
	common.Output
	// WithUpdatedToolOutput replaces the tool result when set.
	WithUpdatedToolOutput(output any) Output
	// WithAdditionalContext injects model context.
	WithAdditionalContext(text string) Output
	event.CommonSetters[toolResponse, Output]
}

type output struct {
	event.CommonState[output, toolResponse, Output]
}

type toolResponse struct {
	event.DecisionFields
	updatedToolOutput any
}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Common.IsZero() && o.Fields.IsZero() && o.Fields.updatedToolOutput == nil
}

// Stop reports whether remaining handlers should be skipped.
func (o output) Stop() bool {
	return o.Common.Stop() || o.Fields.Block
}

// WithUpdatedToolOutput replaces the tool result when set.
func (o output) WithUpdatedToolOutput(output any) Output {
	o.Fields.updatedToolOutput = common.CloneJSONValue(output)
	return o
}

// WithAdditionalContext injects model context.
func (o output) WithAdditionalContext(text string) Output {
	o.Fields.Context = text
	return o
}

func (f toolResponse) encodeInto(top, hso map[string]any) {
	f.Apply(top, hso)
	if f.updatedToolOutput != nil {
		hso["updatedToolOutput"] = f.updatedToolOutput
	}
}

// EncodeCommon renders this output as Claude Code stdout JSON.
func (f toolResponse) EncodeCommon(common event.Common) ([]byte, int, error) {
	return event.MarshalCommonOutput(f.EventName, common, f.encodeInto)
}

// WithCommon rebuilds the response with replacement common fields.
func (f toolResponse) WithCommon(common event.Common) Output {
	return event.NewResponse[output](common, f)
}

// MergeFields folds the response fields for this event.
func (f toolResponse) MergeFields(b toolResponse, mergedCommon event.Common, warnings []string) (common.Output, []string, error) {
	updatedToolOutput, w := common.TakeLastAny("updatedToolOutput", f.updatedToolOutput, b.updatedToolOutput)
	if w != "" {
		warnings = append(warnings, w)
	}
	merged := toolResponse{
		DecisionFields:    f.Merge(b.DecisionFields),
		updatedToolOutput: updatedToolOutput,
	}
	return merged.WithCommon(mergedCommon), warnings, nil
}

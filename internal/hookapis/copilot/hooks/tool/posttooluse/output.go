package posttooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the response for PostToolUse events.
// Construct via the builders in this package and With* methods. A nil value is a no-op.
type Output interface {
	common.Output
	isOutput()
	// WithModifiedResult replaces the tool result text when set.
	WithModifiedResult(result string) Output
}

type output struct {
	common.ResponseState[output, toolResultFields]
}

type toolResultFields struct {
	modifiedResult    string
	additionalContext string
}

func (f toolResultFields) response() output {
	return output{common.ResponseState[output, toolResultFields]{Fields: f}}
}

func (output) isOutput() {}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Fields.modifiedResult == "" && o.Fields.additionalContext == ""
}

// WithModifiedResult replaces the tool result text when set.
func (o output) WithModifiedResult(result string) Output {
	o.Fields.modifiedResult = result
	return o
}

// EncodeFields renders this output as Copilot stdout JSON.
func (f toolResultFields) EncodeFields() ([]byte, int, error) {
	out := map[string]any{}
	if f.modifiedResult != "" {
		out["modified_result"] = map[string]any{
			"result_type":         "success",
			"text_result_for_llm": f.modifiedResult,
		}
	}
	if f.additionalContext != "" {
		out["additional_context"] = f.additionalContext
	}
	return common.EncodeObject(out)
}

// MergeFields folds the response fields for this event.
func (f toolResultFields) MergeFields(b toolResultFields) (common.Output, []string, error) {
	modifiedResult, warn := common.TakeLastString("modified_result", f.modifiedResult, b.modifiedResult)
	var warnings []string
	if warn != "" {
		warnings = append(warnings, warn)
	}
	return toolResultFields{
		modifiedResult:    modifiedResult,
		additionalContext: common.JoinContextStrings(f.additionalContext, b.additionalContext),
	}.response(), warnings, nil
}

// Stop reports whether remaining handlers should be skipped.
func (o output) Stop() bool {
	return false
}

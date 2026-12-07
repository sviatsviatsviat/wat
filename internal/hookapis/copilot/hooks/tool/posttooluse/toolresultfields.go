package posttooluse

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type toolResultFields struct {
	modifiedResult    string
	additionalContext string
}

func (f toolResultFields) response() output {
	return output{common.ResponseState[output, toolResultFields]{Fields: f}}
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

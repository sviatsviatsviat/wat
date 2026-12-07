package event

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type postToolOutputFields struct {
	updatedMCPOutput  any
	additionalContext string
}

func (f postToolOutputFields) response() postToolOutput {
	return postToolOutput{common.ResponseState[postToolOutput, postToolOutputFields]{Fields: f}}
}

// EncodeFields renders this output as Cursor stdout JSON.
func (f postToolOutputFields) EncodeFields() ([]byte, int, error) {
	out := map[string]any{}
	if f.updatedMCPOutput != nil {
		out["updated_mcp_tool_output"] = f.updatedMCPOutput
	}
	if f.additionalContext != "" {
		out["additional_context"] = f.additionalContext
	}
	return common.EncodeObject(out)
}

// MergeFields folds the response fields for this event.
func (f postToolOutputFields) MergeFields(b postToolOutputFields) (common.Output, []string, error) {
	var warnings []string
	updatedMCPOutput := f.updatedMCPOutput
	if b.updatedMCPOutput != nil {
		if f.updatedMCPOutput != nil {
			warnings = append(warnings, common.OverwriteWarning("updatedMCPOutput"))
		}
		updatedMCPOutput = b.updatedMCPOutput
	}
	return postToolOutputFields{
		updatedMCPOutput:  updatedMCPOutput,
		additionalContext: common.JoinContextStrings(f.additionalContext, b.additionalContext),
	}.response(), warnings, nil
}

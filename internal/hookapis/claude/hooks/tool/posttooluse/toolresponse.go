package posttooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

type toolResponse struct {
	event.DecisionFields
	updatedToolOutput any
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

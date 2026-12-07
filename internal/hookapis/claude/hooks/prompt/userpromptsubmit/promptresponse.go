package userpromptsubmit

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

type promptResponse struct {
	event.DecisionFields
	sessionTitle           string
	suppressOriginalPrompt bool
}

func (f promptResponse) encodeInto(top, hso map[string]any) {
	f.Apply(top, hso)
	if f.sessionTitle != "" {
		hso["sessionTitle"] = f.sessionTitle
	}
	if f.suppressOriginalPrompt {
		hso["suppressOriginalPrompt"] = true
	}
}

// EncodeCommon renders this output as Claude Code stdout JSON.
func (f promptResponse) EncodeCommon(common event.Common) ([]byte, int, error) {
	return event.MarshalCommonOutput(hookEventName, common, f.encodeInto)
}

// WithCommon rebuilds the response with replacement common fields.
func (f promptResponse) WithCommon(common event.Common) Output {
	return event.NewResponse[output](common, f)
}

// MergeFields folds the response fields for this event.
func (f promptResponse) MergeFields(b promptResponse, mergedCommon event.Common, warnings []string) (common.Output, []string, error) {
	sessionTitle, w := common.TakeLastString("sessionTitle", f.sessionTitle, b.sessionTitle)
	if w != "" {
		warnings = append(warnings, w)
	}
	merged := promptResponse{
		DecisionFields:         f.Merge(b.DecisionFields),
		sessionTitle:           sessionTitle,
		suppressOriginalPrompt: f.suppressOriginalPrompt || b.suppressOriginalPrompt,
	}
	return merged.WithCommon(mergedCommon), warnings, nil
}

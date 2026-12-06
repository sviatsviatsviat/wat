package messagedisplay

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the response for this hook event.
// Construct via the builders in this package and With* methods.
// A nil value is a no-op.
type Output interface {
	common.Output
	event.CommonSetters[displayResult, Output]
}

type output struct {
	event.CommonState[output, displayResult, Output]
}

type displayResult struct {
	displayContent *string
}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Common.IsZero() && o.Fields.displayContent == nil
}

func (f displayResult) encodeInto(top, hso map[string]any) {
	if f.displayContent != nil {
		hso["displayContent"] = *f.displayContent
	}
}

// EncodeCommon renders this output as Claude Code stdout JSON.
func (f displayResult) EncodeCommon(common event.Common) ([]byte, int, error) {
	return event.MarshalCommonOutput(hookEventName, common, f.encodeInto)
}

// WithCommon rebuilds the response with replacement common fields.
func (f displayResult) WithCommon(common event.Common) Output {
	return event.NewResponse[output](common, f)
}

// MergeFields folds the response fields for this event.
func (f displayResult) MergeFields(b displayResult, mergedCommon event.Common, warnings []string) (common.Output, []string, error) {
	displayContent, w := common.TakeLastPtr("displayContent", f.displayContent, b.displayContent)
	if w != "" {
		warnings = append(warnings, w)
	}
	merged := displayResult{
		displayContent: displayContent,
	}
	return merged.WithCommon(mergedCommon), warnings, nil
}

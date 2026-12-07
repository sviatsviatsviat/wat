package permissiondenied

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

type retryFields struct {
	retry bool
}

func (f retryFields) encodeInto(top, hso map[string]any) {
	if f.retry {
		hso["retry"] = true
	}
}

// EncodeCommon renders this output as Claude Code stdout JSON.
func (f retryFields) EncodeCommon(common event.Common) ([]byte, int, error) {
	return event.MarshalCommonOutput(hookEventName, common, f.encodeInto)
}

// WithCommon rebuilds the response with replacement common fields.
func (f retryFields) WithCommon(common event.Common) Output {
	return event.NewResponse[output](common, f)
}

// MergeFields folds the response fields for this event.
func (f retryFields) MergeFields(b retryFields, mergedCommon event.Common, warnings []string) (common.Output, []string, error) {
	merged := retryFields{
		retry: f.retry || b.retry,
	}
	return merged.WithCommon(mergedCommon), warnings, nil
}

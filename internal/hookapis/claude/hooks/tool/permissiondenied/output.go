package permissiondenied

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the response for this hook event.
// Construct via the builders in this package and With* methods.
// A nil value is a no-op.
type Output interface {
	common.Output
	event.CommonSetters[retryFields, Output]
}

type output struct {
	event.CommonState[output, retryFields, Output]
}

type retryFields struct {
	retry bool
}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Common.IsZero() && !o.Fields.retry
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

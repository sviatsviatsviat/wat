package event

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type commonOutputFields struct {
	eventName         string
	additionalContext string
}

func (f commonOutputFields) encodeInto(top, hso map[string]any) {
	ApplyAdditionalContext(hso, f.additionalContext)
}

// EncodeCommon renders this output as Claude Code stdout JSON.
func (f commonOutputFields) EncodeCommon(common Common) ([]byte, int, error) {
	return MarshalCommonOutput(f.eventName, common, f.encodeInto)
}

// WithCommon rebuilds the response with replacement common fields.
func (f commonOutputFields) WithCommon(common Common) CommonOutput {
	return NewResponse[commonOutput](common, f)
}

// MergeFields folds the response fields for this event.
func (f commonOutputFields) MergeFields(b commonOutputFields, mergedCommon Common, warnings []string) (common.Output, []string, error) {
	eventName := f.eventName
	if eventName == "" {
		eventName = b.eventName
	}
	merged := commonOutputFields{
		eventName:         eventName,
		additionalContext: common.JoinContextStrings(f.additionalContext, b.additionalContext),
	}
	return merged.WithCommon(mergedCommon), warnings, nil
}

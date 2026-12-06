package event

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// CommonOutput is a shared-fields-only response for events that only accept those fields.
// Construct via the builders in this package and With* methods. A nil value is a no-op.
type CommonOutput interface {
	common.Output
	// WithAdditionalContext injects model context.
	WithAdditionalContext(text string) CommonOutput
	CommonSetters[commonOutputFields, CommonOutput]
}

type commonOutput struct {
	CommonState[commonOutput, commonOutputFields, CommonOutput]
}

type commonOutputFields struct {
	eventName         string
	additionalContext string
}

// ContextOutput returns a CommonOutput with eventName and optional additional context.
func ContextOutput(eventName, text string) CommonOutput {
	return commonOutputFields{eventName: eventName, additionalContext: text}.WithCommon(Common{})
}

// IsZero reports whether this hook response is empty.
func (o commonOutput) IsZero() bool {
	return o.Common.IsZero() && o.Fields.additionalContext == ""
}

// WithAdditionalContext injects model context.
func (o commonOutput) WithAdditionalContext(text string) CommonOutput {
	o.Fields.additionalContext = text
	return o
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

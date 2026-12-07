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

// ContextOutput returns a CommonOutput with eventName and optional additional context.
func ContextOutput(eventName, text string) CommonOutput {
	return commonOutputFields{eventName: eventName, additionalContext: text}.WithCommon(Common{})
}

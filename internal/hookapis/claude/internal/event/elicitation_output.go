package event

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// ElicitationOutput is the response to an elicitation event E. A nil response
// has no effect.
type ElicitationOutput[E common.Event] interface {
	common.Output
	// WithContent sets the elicitation response content.
	WithContent(content map[string]any) ElicitationOutput[E]
	CommonSetters[elicitationOutputFields[E], ElicitationOutput[E]]
}

// ElicitationAction sets the response action for E. An empty action is absent.
// cloneContent makes WithContent take a shallow snapshot of its input.
func ElicitationAction[E common.Event](action string, cloneContent bool) ElicitationOutput[E] {
	return elicitationOutputFields[E]{action: action, cloneContent: cloneContent}.WithCommon(Common{})
}

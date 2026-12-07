package event

import (
	"maps"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

type elicitationOutput[E common.Event] struct {
	CommonState[elicitationOutput[E], elicitationOutputFields[E], ElicitationOutput[E]]
}

// IsZero reports whether this hook response is empty.
func (o elicitationOutput[E]) IsZero() bool {
	return o.Common.IsZero() && o.Fields.action == "" && o.Fields.content == nil
}

// Stop reports whether remaining handlers should be skipped.
func (o elicitationOutput[E]) Stop() bool {
	return o.Common.Stop() || o.Fields.action == "decline" || o.Fields.action == "cancel"
}

// WithContent sets the elicitation response content.
func (o elicitationOutput[E]) WithContent(content map[string]any) ElicitationOutput[E] {
	if o.Fields.cloneContent {
		content = maps.Clone(content)
	}
	o.Fields.content = content
	return o
}

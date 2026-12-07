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

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Common.IsZero() && o.Fields.displayContent == nil
}

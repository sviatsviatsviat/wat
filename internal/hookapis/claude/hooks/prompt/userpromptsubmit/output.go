package userpromptsubmit

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the response for this hook event.
// Construct via the builders in this package and With* methods.
// A nil value is a no-op.
type Output interface {
	common.Output
	// WithAdditionalContext injects model context.
	WithAdditionalContext(text string) Output
	// WithSessionTitle sets the session title.
	WithSessionTitle(title string) Output
	// WithSuppressOriginalPrompt suppresses the original prompt when true.
	WithSuppressOriginalPrompt(v bool) Output
	event.CommonSetters[promptResponse, Output]
}

type output struct {
	event.CommonState[output, promptResponse, Output]
}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return o.Common.IsZero() && o.Fields.IsZero() && o.Fields.sessionTitle == "" && !o.Fields.suppressOriginalPrompt
}

// Stop reports whether remaining handlers should be skipped.
func (o output) Stop() bool {
	return o.Common.Stop() || o.Fields.Block
}

// WithAdditionalContext injects model context.
func (o output) WithAdditionalContext(text string) Output {
	o.Fields.Context = text
	return o
}

// WithSessionTitle sets the session title.
func (o output) WithSessionTitle(title string) Output {
	o.Fields.sessionTitle = title
	return o
}

// WithSuppressOriginalPrompt suppresses the original prompt when true.
func (o output) WithSuppressOriginalPrompt(v bool) Output {
	o.Fields.suppressOriginalPrompt = v
	return o
}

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

type promptResponse struct {
	event.DecisionFields
	sessionTitle           string
	suppressOriginalPrompt bool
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

func (f promptResponse) encodeInto(top, hso map[string]any) {
	f.Apply(top, hso)
	if f.sessionTitle != "" {
		hso["sessionTitle"] = f.sessionTitle
	}
	if f.suppressOriginalPrompt {
		hso["suppressOriginalPrompt"] = true
	}
}

// EncodeCommon renders this output as Claude Code stdout JSON.
func (f promptResponse) EncodeCommon(common event.Common) ([]byte, int, error) {
	return event.MarshalCommonOutput(hookEventName, common, f.encodeInto)
}

// WithCommon rebuilds the response with replacement common fields.
func (f promptResponse) WithCommon(common event.Common) Output {
	return event.NewResponse[output](common, f)
}

// MergeFields folds the response fields for this event.
func (f promptResponse) MergeFields(b promptResponse, mergedCommon event.Common, warnings []string) (common.Output, []string, error) {
	sessionTitle, w := common.TakeLastString("sessionTitle", f.sessionTitle, b.sessionTitle)
	if w != "" {
		warnings = append(warnings, w)
	}
	merged := promptResponse{
		DecisionFields:         f.Merge(b.DecisionFields),
		sessionTitle:           sessionTitle,
		suppressOriginalPrompt: f.suppressOriginalPrompt || b.suppressOriginalPrompt,
	}
	return merged.WithCommon(mergedCommon), warnings, nil
}

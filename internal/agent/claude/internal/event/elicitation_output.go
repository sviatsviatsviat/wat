package event

import (
	"maps"

	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// ElicitationOutput is the response to an elicitation event E. A nil response
// has no effect.
type ElicitationOutput[E hookkit.Event] interface {
	hookkit.Output
	// WithContent sets the elicitation response content.
	WithContent(content map[string]any) ElicitationOutput[E]
	CommonSetters[elicitationOutputFields[E], ElicitationOutput[E]]
}

type elicitationOutput[E hookkit.Event] struct {
	CommonState[elicitationOutput[E], elicitationOutputFields[E], ElicitationOutput[E]]
}

type elicitationOutputFields[E hookkit.Event] struct {
	action       string
	content      map[string]any
	cloneContent bool
}

// ElicitationAction sets the response action for E. An empty action is absent.
// cloneContent makes WithContent take a shallow snapshot of its input.
func ElicitationAction[E hookkit.Event](action string, cloneContent bool) ElicitationOutput[E] {
	return elicitationOutputFields[E]{action: action, cloneContent: cloneContent}.WithCommon(Common{})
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

func (f elicitationOutputFields[E]) encodeInto(top, hso map[string]any) {
	if f.action != "" {
		hso["action"] = f.action
	}
	if f.content != nil {
		hso["content"] = f.content
	}
}

// EncodeCommon renders this output as Claude Code stdout JSON.
func (f elicitationOutputFields[E]) EncodeCommon(common Common) ([]byte, int, error) {
	var native E
	return MarshalCommonOutput(native.EventName(), common, f.encodeInto)
}

// WithCommon rebuilds the response with replacement common fields.
func (f elicitationOutputFields[E]) WithCommon(common Common) ElicitationOutput[E] {
	return NewResponse[elicitationOutput[E]](common, f)
}

// MergeFields folds the response fields for this event.
func (f elicitationOutputFields[E]) MergeFields(b elicitationOutputFields[E], mergedCommon Common, warnings []string) (hookkit.Output, []string, error) {
	action, _ := hookkit.MergeRankedString(f.action, "", b.action, "", hookkit.ElicitationActionRankString)
	content, w := hookkit.TakeLastMap("content", f.content, b.content)
	if w != "" {
		warnings = append(warnings, w)
	}
	merged := elicitationOutputFields[E]{
		action:       action,
		content:      content,
		cloneContent: f.cloneContent,
	}
	return merged.WithCommon(mergedCommon), warnings, nil
}

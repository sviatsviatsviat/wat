package event

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type elicitationOutputFields[E common.Event] struct {
	action       string
	content      map[string]any
	cloneContent bool
}

func (f elicitationOutputFields[E]) encodeInto(_, hso map[string]any) {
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
func (f elicitationOutputFields[E]) MergeFields(b elicitationOutputFields[E], mergedCommon Common, warnings []string) (common.Output, []string, error) {
	action, _ := common.MergeRankedString(f.action, "", b.action, "", common.ElicitationActionRankString)
	content, w := common.TakeLastMap("content", f.content, b.content)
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

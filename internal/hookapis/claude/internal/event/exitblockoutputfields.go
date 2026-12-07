package event

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type exitBlockOutputFields struct {
	eventName         string
	blockExit         bool
	reason            string
	additionalContext string
}

func (f exitBlockOutputFields) encodeInto(top, hso map[string]any) {
	ApplyAdditionalContext(hso, f.additionalContext)
}

// EncodeCommon renders JSON on SuccessExit, or a plain-text reason with BlockExit.
func (f exitBlockOutputFields) EncodeCommon(common Common) ([]byte, int, error) {
	if f.blockExit {
		return []byte(f.reason), BlockExit, nil
	}
	return MarshalCommonOutput(f.eventName, common, f.encodeInto)
}

// WithCommon rebuilds the response with replacement common fields.
func (f exitBlockOutputFields) WithCommon(common Common) ExitBlockOutput {
	return NewResponse[exitBlockOutput](common, f)
}

// MergeFields folds the response fields for this event.
func (f exitBlockOutputFields) MergeFields(b exitBlockOutputFields, mergedCommon Common, warnings []string) (common.Output, []string, error) {
	blockExit := f.blockExit || b.blockExit
	reason, w := common.TakeLastString("reason", f.reason, b.reason)
	if w != "" {
		warnings = append(warnings, w)
	}
	// Exit-2 block wins over JSON context; clear context when blocking.
	additionalContext := common.JoinContextStrings(f.additionalContext, b.additionalContext)
	if blockExit {
		additionalContext = ""
		mergedCommon = Common{}
	}
	eventName := f.eventName
	if eventName == "" {
		eventName = b.eventName
	}
	merged := exitBlockOutputFields{
		eventName:         eventName,
		blockExit:         blockExit,
		reason:            reason,
		additionalContext: additionalContext,
	}
	return merged.WithCommon(mergedCommon), warnings, nil
}

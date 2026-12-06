package event

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// ExitBlockOutput is a response for TeammateIdle, TaskCreated, and TaskCompleted.
// Context and continue:false use JSON on SuccessExit. Block encodes BlockExit with
// a plain-text reason marked BodyOnStderr so run writes it to stderr (Claude
// ignores stdout on exit 2). Prefer Block to roll back or continue the action; use
// WithContinue(false) only when stopping the teammate entirely.
type ExitBlockOutput interface {
	common.Output
	// WithAdditionalContext injects model context (JSON path only).
	WithAdditionalContext(text string) ExitBlockOutput
	CommonSetters[exitBlockOutputFields, ExitBlockOutput]
}

type exitBlockOutput struct {
	CommonState[exitBlockOutput, exitBlockOutputFields, ExitBlockOutput]
}

type exitBlockOutputFields struct {
	eventName         string
	blockExit         bool
	reason            string
	additionalContext string
}

// ContextExitBlock returns an ExitBlockOutput with optional additional context.
func ContextExitBlock(eventName, text string) ExitBlockOutput {
	return exitBlockOutputFields{eventName: eventName, additionalContext: text}.WithCommon(Common{})
}

// BlockExitBlock returns an ExitBlockOutput that encodes BlockExit with reason.
func BlockExitBlock(eventName, reason string) ExitBlockOutput {
	return exitBlockOutputFields{eventName: eventName, blockExit: true, reason: reason}.WithCommon(Common{})
}

// IsZero reports whether this hook response is empty.
func (o exitBlockOutput) IsZero() bool {
	return o.Common.IsZero() && !o.Fields.blockExit && o.Fields.reason == "" && o.Fields.additionalContext == ""
}

// Stop reports whether remaining handlers should be skipped.
func (o exitBlockOutput) Stop() bool {
	return o.Common.Stop() || o.Fields.blockExit
}

// WithAdditionalContext injects model context (JSON path only).
func (o exitBlockOutput) WithAdditionalContext(text string) ExitBlockOutput {
	o.Fields.additionalContext = text
	return o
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

// BodyOnStderr reports whether Encode's body should be written to stderr.
// BlockExit reasons go to stderr; Claude ignores stdout on exit 2.
func (o exitBlockOutput) BodyOnStderr() bool {
	return o.Fields.blockExit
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

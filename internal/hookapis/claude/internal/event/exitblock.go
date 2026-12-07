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

// ContextExitBlock returns an ExitBlockOutput with optional additional context.
func ContextExitBlock(eventName, text string) ExitBlockOutput {
	return exitBlockOutputFields{eventName: eventName, additionalContext: text}.WithCommon(Common{})
}

// BlockExitBlock returns an ExitBlockOutput that encodes BlockExit with reason.
func BlockExitBlock(eventName, reason string) ExitBlockOutput {
	return exitBlockOutputFields{eventName: eventName, blockExit: true, reason: reason}.WithCommon(Common{})
}

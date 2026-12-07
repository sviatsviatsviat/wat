package event

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type postToolOutput struct {
	common.ResponseState[postToolOutput, postToolOutputFields]
}

func (postToolOutput) isPostToolOutput() {}

// IsZero reports whether this hook response is empty.
func (o postToolOutput) IsZero() bool {
	return o.Fields.updatedMCPOutput == nil && o.Fields.additionalContext == ""
}

// WithUpdatedMCPOutput replaces MCP tool output when set.
// Cursor honors this on postToolUse for MCP tools only, not afterMCPExecution.
func (o postToolOutput) WithUpdatedMCPOutput(output any) PostToolOutput {
	o.Fields.updatedMCPOutput = output
	return o
}

// WithAdditionalContext injects model context.
func (o postToolOutput) WithAdditionalContext(text string) PostToolOutput {
	o.Fields.additionalContext = text
	return o
}

// Stop reports whether remaining handlers should be skipped.
func (o postToolOutput) Stop() bool {
	return false
}

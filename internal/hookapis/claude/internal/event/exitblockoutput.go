package event

type exitBlockOutput struct {
	CommonState[exitBlockOutput, exitBlockOutputFields, ExitBlockOutput]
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

// BodyOnStderr reports whether Encode's body should be written to stderr.
// BlockExit reasons go to stderr; Claude ignores stdout on exit 2.
func (o exitBlockOutput) BodyOnStderr() bool {
	return o.Fields.blockExit
}

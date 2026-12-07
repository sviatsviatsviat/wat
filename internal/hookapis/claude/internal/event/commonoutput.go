package event

type commonOutput struct {
	CommonState[commonOutput, commonOutputFields, CommonOutput]
}

// IsZero reports whether this hook response is empty.
func (o commonOutput) IsZero() bool {
	return o.Common.IsZero() && o.Fields.additionalContext == ""
}

// WithAdditionalContext injects model context.
func (o commonOutput) WithAdditionalContext(text string) CommonOutput {
	o.Fields.additionalContext = text
	return o
}

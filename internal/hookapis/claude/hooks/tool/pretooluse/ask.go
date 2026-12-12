package pretooluse

// Ask returns an ask verdict with an agent-facing reason.
func Ask(reason string) *Output {
	return toolDecision{reason: reason}.response()
}

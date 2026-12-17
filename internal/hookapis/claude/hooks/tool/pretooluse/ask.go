package pretooluse

// Ask returns an ask verdict with an agent-facing reason.
func Ask(reason string) *Output {
	return &Output{reason: reason}
}

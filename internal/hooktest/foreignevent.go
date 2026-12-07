package hooktest

type foreignEvent struct{}

// EventName returns a name no agent uses.
func (foreignEvent) EventName() string { return "Foreign" }

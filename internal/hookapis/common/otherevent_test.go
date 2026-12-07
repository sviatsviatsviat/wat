package common

type otherEvent struct{}

func (otherEvent) Target() Target { return Target{Event: otherEventName} }

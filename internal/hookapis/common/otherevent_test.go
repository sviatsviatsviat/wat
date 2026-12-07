package common

type otherEvent struct{}

func (otherEvent) EventName() string { return otherEventName }

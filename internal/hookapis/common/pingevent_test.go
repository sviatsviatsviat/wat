package common

type pingEvent struct{ N int }

func (pingEvent) EventName() string { return pingEventName }

func (pingEvent) Target() Target { return testTarget }

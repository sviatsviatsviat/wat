package dispatch

type testEvent struct{ raw string }

func (testEvent) EventName() string { return testEventName }

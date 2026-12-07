package main

// sharedFlags holds CLI flags reused across subcommands.
type sharedFlags struct {
	agent      *string
	event      *string
	failClosed *bool
}

func (f *sharedFlags) agentValue() string {
	if f == nil || f.agent == nil {
		return ""
	}
	return *f.agent
}

func (f *sharedFlags) eventValue() string {
	if f == nil || f.event == nil {
		return ""
	}
	return *f.event
}

func (f *sharedFlags) failClosedValue() bool {
	if f == nil || f.failClosed == nil {
		return false
	}
	return *f.failClosed
}

package common

// Finding is one line of the wat doctor report.
type Finding struct {
	// Subject is what was checked, such as an agent.
	Subject string
	Level   Level
	Message string
	// Fix says what to do about it; empty when there is nothing to say.
	Fix string
}

package doctor

// Diagnosis is one line of the wat doctor report.
type Diagnosis struct {
	// Subject is what was checked, such as an agent.
	Subject string
	Level   Level
	Message string
	// Fix says what to do about it; empty when there is nothing to say.
	Fix string
}

// Level says how bad a Diagnosis is.
type Level int

// The levels: a Warn does not change the exit code of wat doctor, a Fail makes
// it exit 4.
const (
	Pass Level = iota
	Warn
	Fail
)

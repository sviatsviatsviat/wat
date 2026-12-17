package portable

// Subagent describes subagent lifecycle events.
type Subagent struct {
	// ID is the subagent identifier.
	ID string
	// Type is the subagent type.
	Type string
	// Task is the subagent task description.
	Task string
	// Summary is the subagent result summary.
	Summary string
	// Status is the subagent status (completed, error, aborted, end_turn, ...).
	Status string
	// TranscriptPath is the subagent transcript path when provided.
	TranscriptPath string
	// LoopCount is the subagent loop count when available.
	LoopCount int
}

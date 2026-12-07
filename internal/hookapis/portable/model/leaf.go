package model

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

// TurnEnd describes agent stop events.
type TurnEnd struct {
	// Status is the turn-end status when provided.
	Status string
	// LoopCount is how many automatic stop follow-ups have already run when
	// available (Cursor starts at 0; Cursor caps further FollowUp emits with
	// hooks.json loop_limit).
	LoopCount int
	// StopHookActive is true when a stop hook already forced continuation
	// (Claude Stop/SubagentStop; Copilot AgentStop including subagent-scoped
	// Stop). Gate FollowUp on this flag to avoid runaway loops.
	StopHookActive bool
	// LastAssistantMessage is the last assistant message when provided.
	LastAssistantMessage string
}

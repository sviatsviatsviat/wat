package portable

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

package portable

import "github.com/sviatsviatsviat/wat/internal/core/hooks"

// StopEvent is the normalized view of the main agent finishing a turn. Not
// every agent supplies every detail, so nil-check Turn and Subagent.
type StopEvent struct {
	Envelope
	Turn     *TurnEnd
	Subagent *Subagent
}

// StopFromTurn builds the Stop event of the main agent finishing a turn, with
// the turn details the agent reports and no subagent.
func StopFromTurn(env Envelope, turn TurnEnd) *StopEvent {
	return &StopEvent{Envelope: env, Turn: &turn}
}

// StopTarget returns the portable target of StopEvent, which no agent sends.
func StopTarget() hooks.Target {
	return hooks.Target{Agent: Dialect, Event: "Stop"}
}

// StopResult is what a Stop or SubagentStop hook tells the agent. A nil
// *StopResult means no opinion and writes nothing. Build one with FollowUp.
type StopResult struct {
	// FollowUp is the instruction that blocks completion and makes the agent
	// continue. Empty asks for nothing.
	FollowUp string
}

// FollowUp returns a StopResult that blocks the stop and gives the agent text
// as its next instruction.
func FollowUp(text string) *StopResult { return &StopResult{FollowUp: text} }

// StopRun handles one StopEvent. A nil StopResult means the hook has no opinion
// and a non-nil error means it failed.
type StopRun = Run[StopEvent, StopResult]

// NewStopHook returns the portable Stop hook that runs run. A nil run fails
// when the hook is invoked.
func NewStopHook(run StopRun) hooks.Hook { return hooks.NewHook(StopTarget(), run) }

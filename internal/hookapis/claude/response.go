package claude

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// DecisionOutput is a JSON response with optional model context and a block
// decision. A nil response leaves the decision to Claude.
type DecisionOutput = event.DecisionOutput[struct{}]

// ExitBlockOutput is a response for TeammateIdle, TaskCreated, or TaskCompleted.
// A nil response leaves the decision to Claude.
type ExitBlockOutput = event.ExitBlockOutput

// ContextDecision adds model context for a Claude hook with a DecisionOutput.
func ContextDecision(target common.Target, text string) DecisionOutput {
	return event.ContextDecision[struct{}](target.Event, text)
}

// BlockDecision emits a JSON block for a Claude hook with a DecisionOutput.
// Claude processes the decision at exit 0.
func BlockDecision(target common.Target, reason string) DecisionOutput {
	return event.BlockDecision[struct{}](target.Event, reason)
}

// ContextExitBlock adds model context for a Claude hook with an ExitBlockOutput.
func ContextExitBlock(target common.Target, text string) ExitBlockOutput {
	return event.ContextExitBlock(target.Event, text)
}

// BlockExit blocks a Claude hook with an ExitBlockOutput through exit 2 and a
// reason on stderr. WithContinue(false) instead stops the teammate.
func BlockExit(target common.Target, reason string) ExitBlockOutput {
	return event.BlockExitBlock(target.Event, reason)
}

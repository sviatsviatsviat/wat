package event

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const (
	decisionBlock = "block"
)

// ApplyBlock writes a top-level block decision and its optional explanation.
func ApplyBlock(top map[string]any, block bool, reason string) {
	if !block {
		return
	}
	top["decision"] = decisionBlock
	if reason != "" {
		top["reason"] = reason
	}
}

// MergeBlock applies the precedence of Claude's JSON block decisions. A block
// wins over an absent decision, and the explanations of two blocks are joined in
// call order.
func MergeBlock(a bool, aReason string, b bool, bReason string) (bool, string) {
	left, right := "", ""
	if a {
		left = decisionBlock
	}
	if b {
		right = decisionBlock
	}
	decision, reason := common.MergeRankedString(left, aReason, right, bReason, common.BlockDecisionRankString)
	return decision == decisionBlock, reason
}

// DecisionOutput is a response for Claude events that accept top-level
// decision:"block" plus optional additionalContext and shared Common fields.
// Construct via ContextDecision / BlockDecision and With* methods. A nil value
// is a no-op. Encode always uses SuccessExit; Claude only processes JSON on
// exit 0.
type DecisionOutput[E any] interface {
	common.Output
	// WithAdditionalContext injects model context.
	WithAdditionalContext(text string) DecisionOutput[E]
	CommonSetters[decisionOutputFields[E], DecisionOutput[E]]
}

// ContextDecision returns a DecisionOutput[E] with optional additional context.
func ContextDecision[E any](eventName, text string) DecisionOutput[E] {
	return decisionOutputFields[E]{DecisionFields: DecisionFields{EventName: eventName, Context: text}}.WithCommon(Common{})
}

// BlockDecision returns a DecisionOutput[E] with decision:"block" and reason.
func BlockDecision[E any](eventName, reason string) DecisionOutput[E] {
	return decisionOutputFields[E]{DecisionFields: DecisionFields{EventName: eventName, Block: true, Reason: reason}}.WithCommon(Common{})
}

// FollowUpDecision returns a DecisionOutput[E] with decision:"block" and
// reason for an event, such as Stop, where a block keeps the agent working
// instead of denying an action. Unlike BlockDecision, its Stop is false, so
// later hooks still run and their reasons are joined into the same block;
// only continue:false ends the chain.
func FollowUpDecision[E any](eventName, reason string) DecisionOutput[E] {
	return decisionOutputFields[E]{
		DecisionFields: DecisionFields{EventName: eventName, Block: true, Reason: reason},
		blockContinues: true,
	}.WithCommon(Common{})
}

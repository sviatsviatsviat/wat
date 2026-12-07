package event

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const (
	decisionBlock = "block"
)

// DecisionFields holds the block decision and additional context understood
// by several Claude hook events. The zero value makes no decision.
type DecisionFields struct {
	// EventName is the native hook that receives this decision.
	EventName string
	// Block stops the action when true.
	Block bool
	// Reason explains a block to Claude.
	Reason string
	// Context is additional model context.
	Context string
}

// IsZero reports whether the decision would add no response fields.
func (d DecisionFields) IsZero() bool { return !d.Block && d.Reason == "" && d.Context == "" }

// Apply writes the block decision to top and context to hookSpecificOutput.
func (d DecisionFields) Apply(top, hso map[string]any) {
	ApplyBlock(top, d.Block, d.Reason)
	ApplyAdditionalContext(hso, d.Context)
}

// Merge combines the decision and context from other. The first non-empty
// event name is retained for encoding the merged response.
func (d DecisionFields) Merge(other DecisionFields) DecisionFields {
	block, reason := MergeBlock(d.Block, d.Reason, other.Block, other.Reason)
	d.Block, d.Reason = block, reason
	d.Context = common.JoinContextStrings(d.Context, other.Context)
	if d.EventName == "" {
		d.EventName = other.EventName
	}
	return d
}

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

type decisionOutput[E any] struct {
	CommonState[decisionOutput[E], decisionOutputFields[E], DecisionOutput[E]]
}

type decisionOutputFields[E any] struct {
	DecisionFields
	// blockContinues is set by FollowUpDecision: the block keeps the agent
	// working, so it does not end the hook chain.
	blockContinues bool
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

// IsZero reports whether this hook response is empty.
func (o decisionOutput[E]) IsZero() bool {
	return o.Common.IsZero() && o.Fields.IsZero()
}

// Stop reports whether remaining handlers should be skipped: continue:false
// always ends the chain, and a block does too unless it came from
// FollowUpDecision, whose block only keeps the agent working.
func (o decisionOutput[E]) Stop() bool {
	return o.Common.Stop() || (o.Fields.Block && !o.Fields.blockContinues)
}

// WithAdditionalContext injects model context.
func (o decisionOutput[E]) WithAdditionalContext(text string) DecisionOutput[E] {
	o.Fields.Context = text
	return o
}

func (f decisionOutputFields[E]) encodeInto(top, hso map[string]any) {
	f.Apply(top, hso)
}

// EncodeCommon renders this output as Claude Code stdout JSON with SuccessExit.
func (f decisionOutputFields[E]) EncodeCommon(common Common) ([]byte, int, error) {
	return MarshalCommonOutput(f.EventName, common, f.encodeInto)
}

// WithCommon rebuilds the response with replacement common fields.
func (f decisionOutputFields[E]) WithCommon(common Common) DecisionOutput[E] {
	return NewResponse[decisionOutput[E]](common, f)
}

// MergeFields folds the response fields for this event.
func (f decisionOutputFields[E]) MergeFields(b decisionOutputFields[E], mergedCommon Common, warnings []string) (common.Output, []string, error) {
	merged := decisionOutputFields[E]{
		DecisionFields: f.Merge(b.DecisionFields),
		blockContinues: f.blockContinues || b.blockContinues,
	}
	return merged.WithCommon(mergedCommon), warnings, nil
}

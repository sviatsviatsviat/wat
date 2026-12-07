package event

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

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

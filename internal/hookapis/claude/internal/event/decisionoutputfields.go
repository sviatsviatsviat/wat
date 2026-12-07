package event

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type decisionOutputFields[E any] struct {
	DecisionFields
	// blockContinues is set by FollowUpDecision: the block keeps the agent
	// working, so it does not end the hook chain.
	blockContinues bool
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

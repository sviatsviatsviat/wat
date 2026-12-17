package event

import (
	"cmp"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// PermissionResponder merges the PermissionOutput of every hook, the strictest
// decision winning, and ends the run at a denial.
func PermissionResponder() hooks.Responder {
	return hooks.NewResponder(mergePermissionOutputs, stopsAtDenial, encodePermissionOutput)
}

func mergePermissionOutputs(acc, out *PermissionOutput) *PermissionOutput {
	decision, agentMessage := common.MergeRankedString(
		string(acc.decision), acc.agentMessage,
		string(out.decision), out.agentMessage,
		common.PermissionRankString,
	)
	return &PermissionOutput{
		decision:     PermissionDecision(decision),
		userMessage:  cmp.Or(out.userMessage, acc.userMessage),
		agentMessage: agentMessage,
	}
}

func stopsAtDenial(o *PermissionOutput) bool {
	return o.decision == decisionDeny
}

func encodePermissionOutput(o *PermissionOutput) ([]byte, int, error) {
	out := map[string]any{}
	if o.decision != "" {
		out["permission"] = string(o.decision)
	}
	if o.userMessage != "" {
		out["user_message"] = o.userMessage
	}
	if o.agentMessage != "" {
		out["agent_message"] = o.agentMessage
	}
	return common.EncodeObject(out)
}

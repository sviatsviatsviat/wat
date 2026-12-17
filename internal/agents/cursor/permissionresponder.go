package cursor

import (
	"cmp"

	"github.com/sviatsviatsviat/wat/internal/agents/common"
)

func mergePermissionOutputs(acc, out *PermissionOutput) *PermissionOutput {
	decision, agentMessage := common.MergeRankedString(
		string(acc.decision), acc.agentMessage,
		string(out.decision), out.agentMessage,
		common.PermissionRankString,
	)
	return &PermissionOutput{
		decision:     permissionDecision(decision),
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

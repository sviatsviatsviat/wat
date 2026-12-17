package event

import (
	"cmp"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

type permissionOutputFields struct {
	decision     PermissionDecision
	userMessage  string
	agentMessage string
}

func (f permissionOutputFields) response() *PermissionOutput {
	return &PermissionOutput{common.ResponseState[*PermissionOutput, permissionOutputFields]{Fields: f}}
}

func (f permissionOutputFields) EncodeFields() ([]byte, int, error) {
	out := map[string]any{}
	if f.decision != "" {
		out["permission"] = string(f.decision)
	}
	if f.userMessage != "" {
		out["user_message"] = f.userMessage
	}
	if f.agentMessage != "" {
		out["agent_message"] = f.agentMessage
	}
	return common.EncodeObject(out)
}

func (f permissionOutputFields) MergeFields(b permissionOutputFields) (common.Output, error) {
	decision, agentMessage := common.MergeRankedString(
		string(f.decision), f.agentMessage,
		string(b.decision), b.agentMessage,
		common.PermissionRankString,
	)
	return permissionOutputFields{
		decision:     PermissionDecision(decision),
		userMessage:  cmp.Or(b.userMessage, f.userMessage),
		agentMessage: agentMessage,
	}.response(), nil
}

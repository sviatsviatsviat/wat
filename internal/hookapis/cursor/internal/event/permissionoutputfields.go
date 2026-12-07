package event

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type permissionOutputFields struct {
	decision     PermissionDecision
	userMessage  string
	agentMessage string
}

func (f permissionOutputFields) response() permissionOutput {
	return permissionOutput{common.ResponseState[permissionOutput, permissionOutputFields]{Fields: f}}
}

// EncodeFields renders this output as Cursor stdout JSON.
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

// MergeFields folds the response fields for this event.
func (f permissionOutputFields) MergeFields(b permissionOutputFields) (common.Output, []string, error) {
	decision, agentMessage := common.MergeRankedString(
		string(f.decision), f.agentMessage,
		string(b.decision), b.agentMessage,
		common.PermissionRankString,
	)
	userMessage, w := common.TakeLastString("userMessage", f.userMessage, b.userMessage)
	return permissionOutputFields{
		decision:     PermissionDecision(decision),
		userMessage:  userMessage,
		agentMessage: agentMessage,
	}.response(), common.Warnings(w), nil
}

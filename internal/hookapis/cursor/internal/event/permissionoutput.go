package event

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type permissionOutput struct {
	common.ResponseState[permissionOutput, permissionOutputFields]
}

func (permissionOutput) isPermissionOutput() {}

func (o permissionOutput) IsZero() bool {
	return o.Fields.decision == "" && o.Fields.userMessage == "" && o.Fields.agentMessage == ""
}

func (o permissionOutput) Stop() bool {
	return o.Fields.decision == DecisionDeny
}

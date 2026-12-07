package event

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type permissionOutput struct {
	common.ResponseState[permissionOutput, permissionOutputFields]
}

func (permissionOutput) isPermissionOutput() {}

// IsZero reports whether this hook response is empty.
func (o permissionOutput) IsZero() bool {
	return o.Fields.decision == "" && o.Fields.userMessage == "" && o.Fields.agentMessage == ""
}

// Stop reports whether remaining handlers should be skipped.
func (o permissionOutput) Stop() bool {
	return o.Fields.decision == DecisionDeny
}

package event

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type permissionOutput struct {
	common.ResponseState[permissionOutput, permissionOutputFields]
}

func (permissionOutput) isPermissionOutput() {}

// IsZero reports whether this hook response is empty.
func (o permissionOutput) IsZero() bool {
	return o.Fields.decision == "" && o.Fields.userMessage == "" && o.Fields.agentMessage == "" && o.Fields.updatedInput == nil
}

// WithUpdatedInput replaces tool arguments on preToolUse when set.
func (o permissionOutput) WithUpdatedInput(input map[string]any) PermissionOutput {
	o.Fields.updatedInput = input
	return o
}

// Stop reports whether remaining handlers should be skipped.
func (o permissionOutput) Stop() bool {
	return o.Fields.decision == DecisionDeny
}

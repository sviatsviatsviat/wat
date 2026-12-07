package event

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// PermissionDecision is a permission verdict label on permission-gating events.
type PermissionDecision string

const (
	// DecisionAllow permits the action.
	DecisionAllow PermissionDecision = "allow"
	// DecisionDeny blocks the action.
	DecisionDeny PermissionDecision = "deny"
	// DecisionAsk escalates to the user.
	DecisionAsk PermissionDecision = "ask"
)

// PermissionOutput is the response for permission-gating events.
// Construct via the permission builders and WithUpdatedInput. A nil value is a no-op.
type PermissionOutput interface {
	common.Output
	isPermissionOutput()
	// WithUpdatedInput replaces tool arguments on preToolUse when set.
	WithUpdatedInput(input map[string]any) PermissionOutput
}

// AllowPermission returns an allow verdict.
func AllowPermission() PermissionOutput {
	return permissionOutputFields{decision: DecisionAllow}.response()
}

// DenyPermission returns a deny verdict with an agent-facing message and
// PermissionDenyExit.
func DenyPermission(agentMessage string) PermissionOutput {
	return permissionOutputFields{decision: DecisionDeny, agentMessage: agentMessage}.response()
}

// AskPermission returns an ask verdict with an agent-facing message. Cursor
// enforces ask on beforeShellExecution and beforeMCPExecution; see those
// events' godoc for contrast with preToolUse and subagentStart.
func AskPermission(agentMessage string) PermissionOutput {
	return permissionOutputFields{decision: DecisionAsk, agentMessage: agentMessage}.response()
}

// DenyPermissionUserMessage returns a deny verdict with a user-facing message
// and process exit 0. Cursor's subagentStart and beforeReadFile schemas apply
// permission from JSON and do not use agent_message; exit 2 would re-wrap
// stdout as the user message. Encoding omits chained agent_message /
// updated_input.
func DenyPermissionUserMessage(userMessage string) PermissionOutput {
	return permissionOutputFields{
		decision:        DecisionDeny,
		userMessage:     userMessage,
		denyExitZero:    true,
		userMessageOnly: true,
	}.response()
}

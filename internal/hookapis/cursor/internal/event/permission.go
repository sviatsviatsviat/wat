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
// Construct via the permission builders and With* methods. A nil value is a no-op.
type PermissionOutput interface {
	common.Output
	isPermissionOutput()
	// WithUserMessage sets a user-facing message.
	WithUserMessage(msg string) PermissionOutput
	// WithAgentMessage sets an agent-facing message.
	WithAgentMessage(msg string) PermissionOutput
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

// NoopPermission returns an empty response (silent stdout), the base for
// chaining With* methods without a verdict.
func NoopPermission() PermissionOutput {
	return permissionOutput{}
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

// PermissionOnlyAllow returns an allow verdict that encodes only permission.
// Cursor's beforeTabFileRead schema accepts allow|deny and no message fields.
func PermissionOnlyAllow() PermissionOutput {
	return permissionOutputFields{decision: DecisionAllow, permissionOnly: true}.response()
}

// PermissionOnlyDeny returns a deny verdict that encodes only permission with
// process exit 0. Cursor's beforeTabFileRead schema is allow|deny only; exit 0
// lets the host apply the JSON permission field (exit 2 would treat stdout as a
// raw deny message rather than schema JSON).
func PermissionOnlyDeny() PermissionOutput {
	return permissionOutputFields{
		decision:       DecisionDeny,
		denyExitZero:   true,
		permissionOnly: true,
	}.response()
}

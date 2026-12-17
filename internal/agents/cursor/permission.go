package cursor

type permissionDecision string

const (
	decisionDeny permissionDecision = "deny"
	decisionAsk  permissionDecision = "ask"
)

// AskPermission returns an ask verdict with an agent-facing message. Cursor
// enforces ask on beforeShellExecution and beforeMCPExecution; see those
// events' godoc for contrast with preToolUse.
func AskPermission(agentMessage string) *PermissionOutput {
	return &PermissionOutput{decision: decisionAsk, agentMessage: agentMessage}
}

// DenyPermissionUserMessage denies with a user message and exit 0:
// beforeReadFile ignores agent_message, and exit 2 would re-wrap stdout.
func DenyPermissionUserMessage(userMessage string) *PermissionOutput {
	return &PermissionOutput{decision: decisionDeny, userMessage: userMessage}
}

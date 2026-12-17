package cursor

// PermissionOutput is the response for permission-gating events.
// Construct via the permission builders. A nil value is a no-op.
type PermissionOutput struct {
	decision     permissionDecision
	userMessage  string
	agentMessage string
}

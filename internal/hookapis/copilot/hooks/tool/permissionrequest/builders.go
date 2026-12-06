package permissionrequest

const (
	behaviorDeny = "deny"
)

// Allow returns an allow verdict that short-circuits the host permission flow.
func Allow() Output {
	return permissionRequestFields{behavior: "allow"}.response()
}

// Deny returns a hard deny with a permission message, WarnExit (2), and
// Stop so later handlers are skipped. Prefer Deny when the tool must not run.
func Deny(message string) Output {
	return permissionRequestFields{behavior: behaviorDeny, message: message}.response()
}

// SoftDeny returns a soft deny: wire behavior "deny" with exit 0 (no WarnExit)
// and without Stop. Copilot's permissionRequest schema has no "ask" value;
// SoftDeny does not open a user confirmation UI. Prefer Deny to block, or
// Noop to fall through to the host permission service (including user prompting).
func SoftDeny(message string) Output {
	return permissionRequestFields{behavior: behaviorDeny, message: message, suppressWarnExit: true}.response()
}

// Noop returns an empty response so the host permission flow continues.
func Noop() Output {
	return output{}
}

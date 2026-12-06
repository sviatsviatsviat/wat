package permissionrequest

// Allow returns an allow verdict that short-circuits the host permission flow.
func Allow() Output {
	return output{behavior: "allow"}
}

// Deny returns a hard deny with a permission message, WarnExit (2), and
// Stop so later handlers are skipped. Prefer Deny when the tool must not run.
func Deny(message string) Output {
	return output{behavior: "deny", message: message}
}

// SoftDeny returns a soft deny: wire behavior "deny" with exit 0 (no WarnExit)
// and without Stop. Copilot's permissionRequest schema has no "ask" value;
// SoftDeny does not open a user confirmation UI. Prefer Deny to block, or
// Noop to fall through to the host permission service (including user prompting).
func SoftDeny(message string) Output {
	return output{behavior: "deny", message: message, suppressWarnExit: true}
}

// Noop returns an empty response so the host permission flow continues.
func Noop() Output {
	return output{}
}
